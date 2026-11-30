/* Independent framing implementation of docs/storage-format.md, not a writer. */
#include "segment_v2.h"

static uint32_t u32(const uint8_t *p)
{
    return ((uint32_t)p[0] << 24) | ((uint32_t)p[1] << 16) |
           ((uint32_t)p[2] << 8) | p[3];
}

static uint32_t crc32c(const uint8_t *data, size_t size)
{
    uint32_t crc = UINT32_C(0xffffffff);
    for (size_t i = 0; i < size; ++i) {
        crc ^= data[i];
        for (unsigned bit = 0; bit < 8; ++bit)
            crc = (crc >> 1) ^ ((crc & 1) ? UINT32_C(0x82f63b78) : 0);
    }
    return crc ^ UINT32_C(0xffffffff);
}

static int equal(const uint8_t *a, const uint8_t *b, size_t size)
{
    for (size_t i = 0; i < size; ++i)
        if (a[i] != b[i])
            return 0;
    return 1;
}

static int alnum(uint8_t c)
{
    return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
           (c >= '0' && c <= '9');
}

enum aegis_frame_v2_status aegis_check_header_v2(
    const uint8_t *data, size_t size, size_t *consumed)
{
    static const uint8_t magic[] = "AEGIS-SEGMENT-V2";
    static const uint8_t zero[8] = {0};
    size_t run_size, total, counters;
    *consumed = 0;
    if (size < 22)
        return AEGIS_FRAME_V2_TRUNCATED;
    if (!equal(data, magic, 16) || data[16] != 0 || data[17] != 2)
        return AEGIS_FRAME_V2_INVALID;
    run_size = u32(data + 18);
    if (run_size == 0 || run_size > 128)
        return AEGIS_FRAME_V2_INVALID;
    total = 22 + run_size + 4 + 8 + 32 + 8 + 4;
    if (size < total)
        return AEGIS_FRAME_V2_TRUNCATED;
    for (size_t i = 0; i < run_size; ++i) {
        uint8_t c = data[22 + i];
        if (!alnum(c) && !(i > 0 && (c == '_' || c == '-')))
            return AEGIS_FRAME_V2_INVALID;
    }
    counters = 22 + run_size;
    if (u32(data + counters) == 0 || equal(data + counters + 4, zero, 8) ||
        crc32c(data, total - 4) != u32(data + total - 4))
        return AEGIS_FRAME_V2_INVALID;
    *consumed = total;
    return AEGIS_FRAME_V2_OK;
}

static enum aegis_frame_v2_status check_record(
    const uint8_t *data, size_t size, size_t *consumed, uint8_t digest[32],
    struct aegis_event_v2_links *links)
{
    size_t body, total;
    uint8_t computed[32];
    *consumed = 0;
    for (size_t i = 0; i < 32; ++i)
        digest[i] = 0;
    if (size < 4)
        return AEGIS_FRAME_V2_TRUNCATED;
    body = u32(data);
    if (body < 32 || body > AEGIS_CANONICAL_V2_MAX + 32U)
        return AEGIS_FRAME_V2_INVALID;
    total = body + 8;
    if (size < total)
        return AEGIS_FRAME_V2_TRUNCATED;
    if (crc32c(data, total - 4) != u32(data + total - 4) ||
        !aegis_check_event_v2_links(data + 4, body - 32, computed, links) ||
        !equal(computed, data + 4 + body - 32, 32))
        return AEGIS_FRAME_V2_INVALID;
    for (size_t i = 0; i < 32; ++i)
        digest[i] = computed[i];
    *consumed = total;
    return AEGIS_FRAME_V2_OK;
}

enum aegis_frame_v2_status aegis_check_record_v2(
    const uint8_t *data, size_t size, size_t *consumed, uint8_t digest[32])
{
    struct aegis_event_v2_links links;
    return check_record(data, size, consumed, digest, &links);
}

static uint64_t u64(const uint8_t *p)
{
    return ((uint64_t)u32(p) << 32) | u32(p + 4);
}

static int same_text(const uint8_t *a, size_t a_size, const uint8_t *b, size_t b_size)
{
    return a_size == b_size && equal(a, b, a_size);
}

enum aegis_frame_v2_status aegis_check_segment_v2(
    const uint8_t *data, size_t size,
    struct aegis_event_v2_links *scratch, size_t capacity,
    size_t *count, uint8_t terminal_hash[32])
{
    size_t offset, run_size, n = 0;
    const uint8_t *previous;
    uint64_t sequence;
    uint8_t digest[32];
    enum aegis_frame_v2_status status;
    *count = 0;
    for (size_t i = 0; i < 32; ++i)
        terminal_hash[i] = 0;
    if (size > AEGIS_SEGMENT_V2_MAX)
        return AEGIS_FRAME_V2_INVALID;
    status = aegis_check_header_v2(data, size, &offset);
    if (status != AEGIS_FRAME_V2_OK)
        return status;
    run_size = u32(data + 18);
    sequence = u64(data + 22 + run_size + 4);
    previous = data + 22 + run_size + 12;
    while (offset < size) {
        size_t consumed;
        struct aegis_event_v2_links links;
        int source_seen = 0;
        if (n >= AEGIS_SEGMENT_V2_RECORDS || n >= capacity)
            return AEGIS_FRAME_V2_INVALID;
        status = check_record(data + offset, size - offset, &consumed, digest, &links);
        if (status != AEGIS_FRAME_V2_OK)
            return status;
        if (!same_text(links.run_id, links.run_size, data + 22, run_size) ||
            links.recorder_sequence != sequence || !equal(links.previous_hash, previous, 32))
            return AEGIS_FRAME_V2_INVALID;
        for (size_t j = n; j > 0; --j) {
            const struct aegis_event_v2_links *prior = scratch + j - 1;
            if (same_text(links.event_id, links.event_size, prior->event_id, prior->event_size))
                return AEGIS_FRAME_V2_INVALID;
            if (!source_seen && links.source == prior->source &&
                same_text(links.source_instance, links.source_size,
                          prior->source_instance, prior->source_size)) {
                if (prior->source_sequence == UINT64_MAX ||
                    links.source_sequence != prior->source_sequence + 1)
                    return AEGIS_FRAME_V2_INVALID;
                source_seen = 1;
            }
        }
        scratch[n++] = links;
        previous = data + offset + consumed - 36;
        offset += consumed;
        if (sequence == UINT64_MAX && offset < size)
            return AEGIS_FRAME_V2_INVALID;
        ++sequence;
    }
    *count = n;
    for (size_t i = 0; i < 32; ++i)
        terminal_hash[i] = previous[i];
    return AEGIS_FRAME_V2_OK;
}

static enum aegis_frame_v2_status check_run(
    const uint8_t *run_id, size_t run_size,
    const struct aegis_segment_v2_image *images, size_t image_count,
    struct aegis_event_v2_links *scratch, size_t capacity,
    size_t *count, uint8_t terminal_hash[32],
    size_t *final_segment_bytes, size_t *incomplete_tail_bytes)
{
    static const uint8_t zero[32] = {0};
    const uint8_t *previous = zero;
    uint64_t sequence = 0;
    size_t n = 0, retained = 0, incomplete = 0;
    *count = 0;
    for (size_t i = 0; i < 32; ++i)
        terminal_hash[i] = 0;
    if (!run_size || run_size > 128 || !image_count || image_count > UINT32_MAX)
        return AEGIS_FRAME_V2_INVALID;
    for (size_t i = 0; i < run_size; ++i)
        if (!alnum(run_id[i]) && !(i && (run_id[i] == '_' || run_id[i] == '-')))
            return AEGIS_FRAME_V2_INVALID;
    for (size_t i = 0; i < image_count; ++i) {
        const uint8_t *data = images[i].data;
        size_t size = images[i].size, offset, local = 0, header_run;
        enum aegis_frame_v2_status status;
        if (size > AEGIS_SEGMENT_V2_MAX)
            return AEGIS_FRAME_V2_INVALID;
        status = aegis_check_header_v2(data, size, &offset);
        if (status != AEGIS_FRAME_V2_OK)
            return status == AEGIS_FRAME_V2_TRUNCATED && i + 1 == image_count
                       ? status : AEGIS_FRAME_V2_INVALID;
        header_run = u32(data + 18);
        if (!same_text(run_id, run_size, data + 22, header_run) ||
            u32(data + 22 + header_run) != i + 1 || sequence == UINT64_MAX ||
            u64(data + 26 + header_run) != sequence + 1 ||
            !equal(data + 34 + header_run, previous, 32) ||
            (offset == size && i + 1 < image_count))
            return AEGIS_FRAME_V2_INVALID;
        while (offset < size) {
            struct aegis_event_v2_links links;
            size_t consumed;
            uint8_t digest[32];
            int source_seen = 0, parent_seen;
            if (local >= AEGIS_SEGMENT_V2_RECORDS ||
                (!final_segment_bytes && n >= capacity) || sequence == UINT64_MAX)
                return AEGIS_FRAME_V2_INVALID;
            status = check_record(data + offset, size - offset, &consumed, digest, &links);
            if (status == AEGIS_FRAME_V2_TRUNCATED && i + 1 == image_count &&
                final_segment_bytes) {
                incomplete = size - offset;
                break;
            }
            if (status != AEGIS_FRAME_V2_OK)
                return status == AEGIS_FRAME_V2_TRUNCATED && i + 1 == image_count
                           ? status : AEGIS_FRAME_V2_INVALID;
            if (n >= capacity || !same_text(links.run_id, links.run_size, run_id, run_size) ||
                links.recorder_sequence != sequence + 1 ||
                !equal(links.previous_hash, previous, 32))
                return AEGIS_FRAME_V2_INVALID;
            parent_seen = !links.parent_size;
            for (size_t j = n; j > 0; --j) {
                const struct aegis_event_v2_links *prior = scratch + j - 1;
                if (same_text(links.event_id, links.event_size, prior->event_id, prior->event_size))
                    return AEGIS_FRAME_V2_INVALID;
                if (same_text(links.parent_id, links.parent_size, prior->event_id, prior->event_size))
                    parent_seen = 1;
                if (!source_seen && links.source == prior->source &&
                    same_text(links.source_instance, links.source_size,
                              prior->source_instance, prior->source_size)) {
                    if (prior->source_sequence == UINT64_MAX ||
                        links.source_sequence != prior->source_sequence + 1)
                        return AEGIS_FRAME_V2_INVALID;
                    source_seen = 1;
                }
            }
            if (!parent_seen || (!source_seen && links.source_sequence != 1))
                return AEGIS_FRAME_V2_INVALID;
            scratch[n++] = links;
            ++local;
            sequence = links.recorder_sequence;
            previous = data + offset + consumed - 36;
            offset += consumed;
        }
        retained = offset;
    }
    *count = n;
    for (size_t i = 0; i < 32; ++i)
        terminal_hash[i] = previous[i];
    if (final_segment_bytes) {
        *final_segment_bytes = retained;
        *incomplete_tail_bytes = incomplete;
    }
    return AEGIS_FRAME_V2_OK;
}

enum aegis_frame_v2_status aegis_check_run_v2(
    const uint8_t *run_id, size_t run_size,
    const struct aegis_segment_v2_image *images, size_t image_count,
    struct aegis_event_v2_links *scratch, size_t capacity,
    size_t *count, uint8_t terminal_hash[32])
{
    return check_run(run_id, run_size, images, image_count, scratch, capacity,
                     count, terminal_hash, 0, 0);
}

enum aegis_frame_v2_status aegis_inspect_tail_v2(
    const uint8_t *run_id, size_t run_size,
    const struct aegis_segment_v2_image *images, size_t image_count,
    struct aegis_event_v2_links *scratch, size_t capacity,
    struct aegis_tail_v2_report *report)
{
    *report = (struct aegis_tail_v2_report){0};
    return check_run(run_id, run_size, images, image_count, scratch, capacity,
                     &report->count, report->terminal_hash,
                     &report->final_segment_bytes, &report->incomplete_tail_bytes);
}
