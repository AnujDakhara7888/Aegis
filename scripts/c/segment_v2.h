#ifndef AEGIS_CHECK_SEGMENT_V2_H
#define AEGIS_CHECK_SEGMENT_V2_H

#include "event_v2.h"

#define AEGIS_RECORD_V2_MAX (AEGIS_CANONICAL_V2_MAX + 40U)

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

#endif
