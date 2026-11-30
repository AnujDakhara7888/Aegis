#ifndef AEGIS_CHECK_EVENT_V2_H
#define AEGIS_CHECK_EVENT_V2_H

#include <stddef.h>
#include <stdint.h>

#define AEGIS_CANONICAL_V2_MAX (128U * 1024U)

/* Borrowed spans into a successfully validated event, valid while input remains
 * unchanged. History checks belong to the segment/run caller. */
struct aegis_event_v2_links {
    const uint8_t *run_id, *event_id, *source_instance, *previous_hash, *parent_id;
    size_t run_size, event_size, source_size, parent_size;
    uint64_t source_sequence, recorder_sequence;
    uint16_t source;
};

/* Independent fixture checker, not a recorder or kernel producer.
 * data points to size readable bytes; digest points to 32 writable bytes and
 * must not overlap data. Returns 1 for a structurally canonical event and its
 * domain-separated hash, or 0 with a zero digest. Does not authenticate source,
 * check run history/blobs, allocate memory, or change input. */
int aegis_check_event_v2(const uint8_t *data, size_t size, uint8_t digest[32]);

/* Same checks/hash, also returning borrowed history fields. links supplies
 * separate writable storage disjoint from input/digest. Both outputs are zero
 * on failure; no partially parsed fields escape. */
int aegis_check_event_v2_links(const uint8_t *data, size_t size,
                             uint8_t digest[32], struct aegis_event_v2_links *links);

#endif
