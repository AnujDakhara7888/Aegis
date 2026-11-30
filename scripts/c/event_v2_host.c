/* Host-only batch test adapter. This does not implement an SBUnix transport. */
#include "event_v2.h"
#include <stdio.h>
#include <string.h>

int main(void)
{
    static uint8_t data[AEGIS_CANONICAL_V2_MAX + 1], before[sizeof(data)];
    uint8_t prefix[4], digest[32], linked_digest[32];
    size_t n;
    while ((n = fread(prefix, 1, sizeof(prefix), stdin)) != 0) {
        uint32_t size;
        int valid;
        struct aegis_event_v2_links links;
        if (n != sizeof(prefix))
            return 2;
        size = ((uint32_t)prefix[0] << 24) | ((uint32_t)prefix[1] << 16) |
               ((uint32_t)prefix[2] << 8) | prefix[3];
        if (size > sizeof(data) || fread(data, 1, size, stdin) != size)
            return 2;
        memcpy(before, data, size);
        memset(digest, 0xa5, sizeof(digest));
        valid = aegis_check_event_v2(data, size, digest);
        memset(&links, 0xa5, sizeof(links));
        if (aegis_check_event_v2_links(data, size, linked_digest, &links) != valid ||
            memcmp(digest, linked_digest, 32) != 0)
            return 3;
        if (!valid && (links.run_id || links.event_id || links.source_instance ||
                       links.previous_hash || links.run_size || links.event_size ||
                       links.source_size || links.source_sequence ||
                       links.recorder_sequence || links.source || links.parent_id ||
                       links.parent_size))
            return 3;
        if (memcmp(data, before, size) != 0)
            return 3;
        if (valid) {
            for (size_t i = 0; i < sizeof(digest); ++i)
                printf("%02x", (unsigned)digest[i]);
            putchar('\n');
        } else {
            for (size_t i = 0; i < sizeof(digest); ++i)
                if (digest[i])
                    return 3;
            puts("INVALID");
        }
    }
    return ferror(stdin) || fflush(stdout) == EOF ? 2 : 0;
}
