/* Host-only test adapter. H/R + u32(size) + bytes; not a transport or CLI. */
#include "segment_v2.h"
#include <stdio.h>
#include <string.h>

int main(void)
{
    static uint8_t data[AEGIS_RECORD_V2_MAX + 1], before[sizeof(data)];
    uint8_t prefix[4], digest[32];
    int kind;
    while ((kind = getchar()) != EOF) {
        uint32_t size;
        size_t consumed = (size_t)-1;
        enum aegis_frame_v2_status status;
        if ((kind != 'H' && kind != 'R') || fread(prefix, 1, 4, stdin) != 4)
            return 2;
        size = ((uint32_t)prefix[0] << 24) | ((uint32_t)prefix[1] << 16) |
               ((uint32_t)prefix[2] << 8) | prefix[3];
        if (size > sizeof(data) || fread(data, 1, size, stdin) != size)
            return 2;
        memcpy(before, data, size);
        memset(digest, 0xa5, sizeof(digest));
        status = kind == 'H' ? aegis_check_header_v2(data, size, &consumed) :
                 aegis_check_record_v2(data, size, &consumed, digest);
        if (memcmp(data, before, size) != 0 || consumed > size)
            return 3;
        if (status == AEGIS_FRAME_V2_OK) {
            printf("OK %zu", consumed);
            if (kind == 'R') {
                putchar(' ');
                for (size_t i = 0; i < sizeof(digest); ++i)
                    printf("%02x", (unsigned)digest[i]);
            }
            putchar('\n');
        } else {
            if (consumed != 0)
                return 3;
            if (kind == 'R')
                for (size_t i = 0; i < sizeof(digest); ++i)
                    if (digest[i])
                        return 3;
            puts(status == AEGIS_FRAME_V2_TRUNCATED ? "TRUNCATED" : "INVALID");
        }
    }
    return ferror(stdin) || fflush(stdout) == EOF ? 2 : 0;
}
