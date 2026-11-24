#ifndef AEGIS_CHECK_EVENT_V2_H
#define AEGIS_CHECK_EVENT_V2_H

#include <stddef.h>
#include <stdint.h>

#define AEGIS_CANONICAL_V2_MAX (128U * 1024U)

/* Independent fixture checker, not a recorder or kernel producer.
 * data points to size readable bytes; digest points to 32 writable bytes and
 * must not overlap data. Returns 1 for a structurally canonical event and its
 * domain-separated hash, or 0 with a zero digest. Does not authenticate source,
 * check run history/blobs, allocate memory, or change input. */
int aegis_check_event_v2(const uint8_t *data, size_t size, uint8_t digest[32]);

#endif
