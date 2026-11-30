#ifndef AEGIS_CHECK_SEGMENT_V2_H
#define AEGIS_CHECK_SEGMENT_V2_H

#include "event_v2.h"

#define AEGIS_RECORD_V2_MAX (AEGIS_CANONICAL_V2_MAX + 40U)
#define AEGIS_SEGMENT_V2_MAX (16U * 1024U * 1024U)
#define AEGIS_SEGMENT_V2_RECORDS 10000U

enum aegis_frame_v2_status {
    AEGIS_FRAME_V2_INVALID = 0,
    AEGIS_FRAME_V2_OK = 1,
    AEGIS_FRAME_V2_TRUNCATED = 2
};

/* Read one header or record from the start of data; trailing bytes are untouched
 * and ignored. data supplies size readable bytes; consumed and digest supply
 * separate writable storage, disjoint from input and each other. On failure,
 * consumed and digest are zero. No allocation, I/O or input mutation.
 * TRUNCATED describes framing only, never permission to repair storage.
 * These functions do not verify segment/run history, limits, blobs or signatures. */
enum aegis_frame_v2_status aegis_check_header_v2(
    const uint8_t *data, size_t size, size_t *consumed);
enum aegis_frame_v2_status aegis_check_record_v2(
    const uint8_t *data, size_t size, size_t *consumed, uint8_t digest[32]);

/* Verify one complete segment and its internal history, anchored to its own
 * header, with the same scope as Go segment.Verify. data supplies size readable
 * bytes; count/terminal_hash supply writable storage disjoint from input and
 * each other. Caller supplies capacity
 * writable scratch entries disjoint from input/count/terminal_hash. Scratch may
 * be overwritten even on error; it is never a verified report. capacity may be
 * zero (scratch may then be null), allowing only a header-only segment.
 * Outputs are record count and terminal hash (header predecessor if empty), or
 * zero on any error, including exhausted scratch capacity. Input is unchanged.
 * No allocation/I/O. Bounded quadratic ID/source comparisons, at most 10000
 * records. Does NOT check cross-segment history, parent existence, blobs,
 * signatures, source authenticity, durability, or authorize tail repair. */
enum aegis_frame_v2_status aegis_check_segment_v2(
    const uint8_t *data, size_t size,
    struct aegis_event_v2_links *scratch, size_t capacity,
    size_t *count, uint8_t terminal_hash[32]);

struct aegis_segment_v2_image {
    const uint8_t *data;
    size_t size;
};

/* Verify ordered images of a complete open run, including global IDs, backward
 * parents and source lifetimes. run_id supplies run_size readable bytes; images
 * supplies image_count entries and each entry supplies size readable bytes.
 * All input must remain quiescent and disjoint from scratch/count/terminal_hash;
 * those writable regions are also mutually disjoint. Scratch has capacity
 * entries for the TOTAL run records, borrows input pointers, and may change on
 * error. Zero capacity/null scratch permits only an empty run. No allocation/I/O.
 * Success returns total count/hash, failure zeroes both. Comparisons are quadratic
 * in total records, bounded by caller capacity; no performance claim. Only final
 * truncation returns TRUNCATED; complete retained history errors take precedence.
 * No blobs, signatures, source authentication, durability or repair permission. */
enum aegis_frame_v2_status aegis_check_run_v2(
    const uint8_t *run_id, size_t run_size,
    const struct aegis_segment_v2_image *images, size_t image_count,
    struct aegis_event_v2_links *scratch, size_t capacity,
    size_t *count, uint8_t terminal_hash[32]);

struct aegis_tail_v2_report {
    size_t count;
    uint8_t terminal_hash[32];
    size_t final_segment_bytes;
    size_t incomplete_tail_bytes;
};

/* Read-only inspection of a complete run or the verified prefix before an
 * incomplete FINAL RECORD. A complete final header is required. Same input,
 * scratch, disjointness and quiescence requirements as aegis_check_run_v2;
 * report is writable and disjoint from all other regions. Capacity bounds only
 * complete retained records, not the incomplete fragment. Success returns OK,
 * count/hash of the retained run and the segment-local final retained boundary
 * plus incomplete byte count (zero for a complete run). Errors zero the whole
 * report; scratch may change. Partial headers, nonterminal truncation, complete
 * corruption and fragments after 10000 complete records fail. No input mutation,
 * allocation, I/O, blob/checkpoint authentication, durability or repair permission.
 * Valid suffix deletion remains undetectable without an external trusted anchor. */
enum aegis_frame_v2_status aegis_inspect_tail_v2(
    const uint8_t *run_id, size_t run_size,
    const struct aegis_segment_v2_image *images, size_t image_count,
    struct aegis_event_v2_links *scratch, size_t capacity,
    struct aegis_tail_v2_report *report);

#endif
