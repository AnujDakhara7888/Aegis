/* Host-only adapter: capacity, run-size, image-count (u32 BE), run bytes,
 * then repeated u32 sizes and images. This is not a kernel transport. */
#include "segment_v2.h"
#include <stdio.h>
#include <string.h>

#define MAX_IMAGES 8U
#define MAX_TOTAL (32U * 1024U * 1024U)
#define MAX_SCRATCH 20000U

static uint32_t u32(const uint8_t *p)
{
    return ((uint32_t)p[0] << 24) | ((uint32_t)p[1] << 16) |
           ((uint32_t)p[2] << 8) | p[3];
}

int main(void)
{
    static uint8_t data[MAX_TOTAL], before[MAX_TOTAL];
    static struct aegis_event_v2_links scratch[MAX_SCRATCH + 1];
    uint8_t prefix[12], run[129], run_before[129], digest[32], guard[sizeof(scratch[0])];
    struct aegis_segment_v2_image images[MAX_IMAGES], images_before[MAX_IMAGES];
    size_t n;
    while ((n = fread(prefix, 1, sizeof(prefix), stdin)) != 0) {
        uint32_t capacity, run_size, image_count;
        size_t total = 0, count = (size_t)-1;
        enum aegis_frame_v2_status status;
        if (n != sizeof(prefix))
            return 2;
        capacity = u32(prefix);
        run_size = u32(prefix + 4);
        image_count = u32(prefix + 8);
        if (capacity > MAX_SCRATCH || run_size > sizeof(run) || image_count > MAX_IMAGES ||
            fread(run, 1, run_size, stdin) != run_size)
            return 2;
        for (size_t i = 0; i < image_count; ++i) {
            uint8_t length[4];
            size_t size;
            if (fread(length, 1, 4, stdin) != 4)
                return 2;
            size = u32(length);
            if (size > AEGIS_SEGMENT_V2_MAX + 1 || size > MAX_TOTAL - total ||
                fread(data + total, 1, size, stdin) != size)
                return 2;
            images[i].data = data + total;
            images[i].size = size;
            total += size;
        }
        memcpy(before, data, total);
        memcpy(run_before, run, run_size);
        memcpy(images_before, images, image_count * sizeof(images[0]));
        memset(digest, 0xa5, sizeof(digest));
        memset(guard, 0xa5, sizeof(guard));
        memcpy(scratch + capacity, guard, sizeof(guard));
        status = aegis_check_run_v2(run, run_size, image_count ? images : 0, image_count,
                                   capacity ? scratch : 0, capacity, &count, digest);
        if (memcmp(before, data, total) || memcmp(run_before, run, run_size) ||
            memcmp(images_before, images, image_count * sizeof(images[0])) ||
            memcmp(scratch + capacity, guard, sizeof(guard)) || count > capacity)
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
