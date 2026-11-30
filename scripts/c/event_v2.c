/* Independent C implementation of docs/canonical-encoding.md, version two.
 * No Go/Python invocation, dynamic allocation, or system calls. */
#include "event_v2.h"

_Static_assert(sizeof(uint32_t) == 4 && sizeof(uint64_t) == 8,
               "checker requires exact-width unsigned integers");

struct reader {
    const uint8_t *data;
    size_t size, offset;
    int ok;
};

struct text {
    const uint8_t *data;
    size_t size;
};

static const uint8_t *take(struct reader *r, size_t n)
{
    const uint8_t *result;
    if (!r->ok || n > r->size - r->offset) {
        r->ok = 0;
        return 0;
    }
    result = r->data + r->offset;
    r->offset += n;
    return result;
}

static uint64_t number(struct reader *r, size_t n)
{
    const uint8_t *p = take(r, n);
    uint64_t result = 0;
    if (p)
        for (size_t i = 0; i < n; ++i)
            result = (result << 8) | p[i];
    return result;
}

static int present(struct reader *r)
{
    uint64_t value = number(r, 1);
    if (value > 1)
        r->ok = 0;
    return value == 1;
}

static int utf8(struct text s)
{
    size_t i = 0;
    while (i < s.size) {
        uint32_t c = s.data[i++], minimum;
        size_t count;
        if (c < 0x80)
            continue;
        if (c >= 0xc2 && c <= 0xdf) {
            count = 1;
            minimum = 0x80;
            c &= 0x1f;
        } else if (c >= 0xe0 && c <= 0xef) {
            count = 2;
            minimum = 0x800;
            c &= 0x0f;
        } else if (c >= 0xf0 && c <= 0xf4) {
            count = 3;
            minimum = 0x10000;
            c &= 0x07;
        } else {
            return 0;
        }
        if (count > s.size - i)
            return 0;
        for (size_t j = 0; j < count; ++j) {
            uint8_t b = s.data[i++];
            if ((b & 0xc0) != 0x80)
                return 0;
            c = (c << 6) | (b & 0x3f);
        }
        if (c < minimum || c > 0x10ffff || (c >= 0xd800 && c <= 0xdfff))
            return 0;
    }
    return 1;
}

static struct text text(struct reader *r, size_t minimum, size_t maximum)
{
    struct text s = {0, 0};
    size_t n = (size_t)number(r, 4);
    if (!r->ok || n < minimum || n > maximum) {
        r->ok = 0;
        return s;
    }
    s.data = take(r, n);
    s.size = n;
    if (r->ok && !utf8(s))
        r->ok = 0;
    return s;
}

static int alphanumeric(uint8_t c)
{
    return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9');
}

static struct text identifier(struct reader *r)
{
    struct text s = text(r, 1, 128);
    if (r->ok) {
        if (!alphanumeric(s.data[0]))
            r->ok = 0;
        for (size_t i = 1; i < s.size; ++i)
            if (!alphanumeric(s.data[i]) && s.data[i] != '_' && s.data[i] != '-')
                r->ok = 0;
    }
    return s;
}

static int compare(struct text a, struct text b)
{
    size_t n = a.size < b.size ? a.size : b.size;
    for (size_t i = 0; i < n; ++i)
        if (a.data[i] != b.data[i])
            return a.data[i] < b.data[i] ? -1 : 1;
    return a.size == b.size ? 0 : (a.size < b.size ? -1 : 1);
}

static void enumeration(struct reader *r, uint64_t maximum)
{
    uint64_t value = number(r, 2);
    if (!value || value > maximum)
        r->ok = 0;
}

static void optional_text(struct reader *r)
{
    if (present(r))
        (void)text(r, 1, 256);
}

static int canonical(const uint8_t *data, size_t size, struct aegis_event_v2_links *links)
{
    static const uint8_t domain[] = "AEGIS-EVENT-V2";
    struct reader r = {data, size, 0, 1};
    struct text run, event, source, parent, last = {0, 0};
    struct aegis_event_v2_links parsed = {0};
    const uint8_t *prefix;
    uint64_t count, payload;
    size_t total = 0;
    int has_payload;
    if (!data || size > AEGIS_CANONICAL_V2_MAX)
        return 0;
    prefix = take(&r, sizeof(domain) - 1);
    if (!prefix)
        return 0;
    for (size_t i = 0; i < sizeof(domain) - 1; ++i)
        if (prefix[i] != domain[i])
            return 0;
    if (number(&r, 2) != 2 || number(&r, 2) != 2)
        return 0;
    run = identifier(&r);
    event = identifier(&r);
    if (present(&r)) {
        parent = identifier(&r);
        if (r.ok && compare(event, parent) == 0)
            return 0;
        parsed.parent_id = parent.data;
        parsed.parent_size = parent.size;
    }
    parsed.source = (uint16_t)number(&r, 2);
    if (!parsed.source || parsed.source > 7)
        return 0;
    source = text(&r, 1, 256);
    parsed.source_sequence = number(&r, 8);
    parsed.recorder_sequence = number(&r, 8);
    if (!parsed.source_sequence || !parsed.recorder_sequence)
        return 0;
    enumeration(&r, 25);               /* kind */
    enumeration(&r, 5);                /* phase */
    if (present(&r) && !number(&r, 8)) /* process */
        return 0;
    optional_text(&r); /* agent */
    if (present(&r))
        (void)number(&r, 8); /* monotonic tick, zero allowed */
    (void)number(&r, 8);     /* signed wall time: every bit pattern is valid */
    optional_text(&r);       /* request */
    if (present(&r))
        (void)take(&r, 32); /* input */
    if (present(&r))
        (void)take(&r, 32); /* output */
    has_payload = present(&r);
    if (has_payload)
        (void)take(&r, 32);
    payload = number(&r, 8);
    if (payload > 1048576 || (!has_payload && payload))
        return 0;
    optional_text(&r);  /* capability */
    enumeration(&r, 4); /* decision */
    enumeration(&r, 7); /* effect */
    enumeration(&r, 6); /* replay */
    optional_text(&r);  /* idempotency */
    parsed.previous_hash = take(&r, 32);
    count = number(&r, 4);
    if (!r.ok || count > 32)
        return 0;
    for (uint64_t i = 0; i < count; ++i) {
        struct text key = text(&r, 1, 64);
        struct text value = text(&r, 0, 4096);
        if (!r.ok || (i && compare(last, key) >= 0))
            return 0;
        total += key.size + value.size;
        if (total > 65536)
            return 0;
        last = key;
    }
    if (!r.ok || r.offset != r.size)
        return 0;
    parsed.run_id = run.data;
    parsed.run_size = run.size;
    parsed.event_id = event.data;
    parsed.event_size = event.size;
    parsed.source_instance = source.data;
    parsed.source_size = source.size;
    *links = parsed;
    return 1;
}

/* SHA-256 compression uses unsigned arithmetic, explicit endian loads, and a
 * 16-word rolling schedule. This is a fixture oracle, not a signing primitive. */
struct sha256 {
    uint32_t h[8];
    uint8_t block[64];
    size_t used;
    uint64_t bytes;
};

static uint32_t rotate(uint32_t x, unsigned n) { return (x >> n) | (x << (32 - n)); }

static void compress(struct sha256 *s)
{
    static const uint32_t k[64] = {
        0x428a2f98U, 0x71374491U, 0xb5c0fbcfU, 0xe9b5dba5U, 0x3956c25bU, 0x59f111f1U, 0x923f82a4U,
        0xab1c5ed5U, 0xd807aa98U, 0x12835b01U, 0x243185beU, 0x550c7dc3U, 0x72be5d74U, 0x80deb1feU,
        0x9bdc06a7U, 0xc19bf174U, 0xe49b69c1U, 0xefbe4786U, 0x0fc19dc6U, 0x240ca1ccU, 0x2de92c6fU,
        0x4a7484aaU, 0x5cb0a9dcU, 0x76f988daU, 0x983e5152U, 0xa831c66dU, 0xb00327c8U, 0xbf597fc7U,
        0xc6e00bf3U, 0xd5a79147U, 0x06ca6351U, 0x14292967U, 0x27b70a85U, 0x2e1b2138U, 0x4d2c6dfcU,
        0x53380d13U, 0x650a7354U, 0x766a0abbU, 0x81c2c92eU, 0x92722c85U, 0xa2bfe8a1U, 0xa81a664bU,
        0xc24b8b70U, 0xc76c51a3U, 0xd192e819U, 0xd6990624U, 0xf40e3585U, 0x106aa070U, 0x19a4c116U,
        0x1e376c08U, 0x2748774cU, 0x34b0bcb5U, 0x391c0cb3U, 0x4ed8aa4aU, 0x5b9cca4fU, 0x682e6ff3U,
        0x748f82eeU, 0x78a5636fU, 0x84c87814U, 0x8cc70208U, 0x90befffaU, 0xa4506cebU, 0xbef9a3f7U,
        0xc67178f2U};
    uint32_t w[16], a = s->h[0], b = s->h[1], c = s->h[2], d = s->h[3];
    uint32_t e = s->h[4], f = s->h[5], g = s->h[6], h = s->h[7];
    for (unsigned i = 0; i < 64; ++i) {
        uint32_t t1, t2;
        if (i < 16) {
            const uint8_t *p = s->block + 4 * i;
            w[i] = ((uint32_t)p[0] << 24) | ((uint32_t)p[1] << 16) | ((uint32_t)p[2] << 8) | p[3];
        } else {
            uint32_t x = w[(i - 15) & 15], y = w[(i - 2) & 15];
            w[i & 15] += (rotate(x, 7) ^ rotate(x, 18) ^ (x >> 3)) + w[(i - 7) & 15] +
                         (rotate(y, 17) ^ rotate(y, 19) ^ (y >> 10));
        }
        t1 = h + (rotate(e, 6) ^ rotate(e, 11) ^ rotate(e, 25)) + ((e & f) ^ (~e & g)) + k[i] +
             w[i & 15];
        t2 = (rotate(a, 2) ^ rotate(a, 13) ^ rotate(a, 22)) + ((a & b) ^ (a & c) ^ (b & c));
        h = g;
        g = f;
        f = e;
        e = d + t1;
        d = c;
        c = b;
        b = a;
        a = t1 + t2;
    }
    s->h[0] += a;
    s->h[1] += b;
    s->h[2] += c;
    s->h[3] += d;
    s->h[4] += e;
    s->h[5] += f;
    s->h[6] += g;
    s->h[7] += h;
}

static void update(struct sha256 *s, const uint8_t *data, size_t size)
{
    for (size_t i = 0; i < size; ++i) {
        s->block[s->used++] = data[i];
        ++s->bytes;
        if (s->used == 64) {
            compress(s);
            s->used = 0;
        }
    }
}

int aegis_check_event_v2_links(const uint8_t *data, size_t size,
                             uint8_t digest[32], struct aegis_event_v2_links *links)
{
    static const uint8_t domain[] = "AEGIS-EVENT-HASH-V2";
    const uint8_t marker = 0x80, zero = 0;
    uint8_t length[8];
    uint64_t bits;
    struct sha256 s = {{0x6a09e667U, 0xbb67ae85U, 0x3c6ef372U, 0xa54ff53aU, 0x510e527fU,
                        0x9b05688cU, 0x1f83d9abU, 0x5be0cd19U},
                       {0},
                       0,
                       0};
    for (size_t i = 0; i < 32; ++i)
        digest[i] = 0;
    *links = (struct aegis_event_v2_links){0};
    if (!canonical(data, size, links))
        return 0;
    update(&s, domain, sizeof(domain) - 1);
    update(&s, data, size);
    bits = s.bytes * 8;
    for (unsigned i = 0; i < 8; ++i)
        length[7 - i] = (uint8_t)(bits >> (8 * i));
    update(&s, &marker, 1);
    while (s.used != 56)
        update(&s, &zero, 1);
    update(&s, length, sizeof(length));
    for (unsigned i = 0; i < 32; ++i)
        digest[i] = (uint8_t)(s.h[i / 4] >> (24 - 8 * (i % 4)));
    return 1;
}

int aegis_check_event_v2(const uint8_t *data, size_t size, uint8_t digest[32])
{
    struct aegis_event_v2_links links;
    return aegis_check_event_v2_links(data, size, digest, &links);
}
