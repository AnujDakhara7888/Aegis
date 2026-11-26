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

enum aegis_frame_v2_status aegis_check_record_v2(
    const uint8_t *data, size_t size, size_t *consumed, uint8_t digest[32])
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
        !aegis_check_event_v2(data + 4, body - 32, computed) ||
        !equal(computed, data + 4 + body - 32, 32))
        return AEGIS_FRAME_V2_INVALID;
    for (size_t i = 0; i < 32; ++i)
        digest[i] = computed[i];
    *consumed = total;
    return AEGIS_FRAME_V2_OK;
}
