/* Host-only whole-segment test adapter: u32 capacity, u32 size, then bytes. */
#include "segment_v2.h"
#include <stdio.h>
#include <string.h>

int main(void)
{
    static uint8_t data[AEGIS_SEGMENT_V2_MAX + 1], before[sizeof(data)];
    static struct aegis_event_v2_links scratch[AEGIS_SEGMENT_V2_RECORDS];
    uint8_t prefix[8], digest[32], guard[sizeof(scratch[0])];
    size_t n;
    while ((n = fread(prefix, 1, sizeof(prefix), stdin)) != 0) {
        uint32_t capacity, size;
        size_t count = (size_t)-1;
        enum aegis_frame_v2_status status;
        if (n != sizeof(prefix))
            return 2;
        capacity = ((uint32_t)prefix[0] << 24) | ((uint32_t)prefix[1] << 16) |
                   ((uint32_t)prefix[2] << 8) | prefix[3];
        size = ((uint32_t)prefix[4] << 24) | ((uint32_t)prefix[5] << 16) |
               ((uint32_t)prefix[6] << 8) | prefix[7];
        if (capacity > AEGIS_SEGMENT_V2_RECORDS || size > sizeof(data) ||
            fread(data, 1, size, stdin) != size)
            return 2;
        memcpy(before, data, size);
        memset(digest, 0xa5, sizeof(digest));
        if (capacity < AEGIS_SEGMENT_V2_RECORDS) {
            memset(guard, 0xa5, sizeof(guard));
            memcpy(scratch + capacity, guard, sizeof(guard));
        }
        status = aegis_check_segment_v2(data, size, capacity ? scratch : 0,
                                       capacity, &count, digest);
        if (memcmp(data, before, size) != 0 || count > capacity)
            return 3;
        if (capacity < AEGIS_SEGMENT_V2_RECORDS &&
            memcmp(scratch + capacity, guard, sizeof(guard)) != 0)
            return 3;
        if (status == AEGIS_FRAME_V2_OK) {
            printf("OK %zu ", count);
            for (size_t i = 0; i < sizeof(digest); ++i)
                printf("%02x", (unsigned)digest[i]);
            putchar('\n');
        } else {
            if (count)
                return 3;
            for (size_t i = 0; i < sizeof(digest); ++i)
                if (digest[i])
                    return 3;
            puts(status == AEGIS_FRAME_V2_TRUNCATED ? "TRUNCATED" : "INVALID");
        }
    }
    return ferror(stdin) || fflush(stdout) == EOF ? 2 : 0;
}
