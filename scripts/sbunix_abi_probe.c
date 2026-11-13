/* Compile-only check against the supplied SBUnix kernel headers.
 * This is not an event/segment vector checker or a kernel enforcement test.
 */
#include <proc.h>
#include <syscall.h>
#include <pmem.h>

#if !defined(__riscv) || __riscv_xlen != 64
#error "Compile this probe for RV64, not the host architecture"
#endif

_Static_assert(sizeof(void *) == 8, "RV64 pointer");
_Static_assert(sizeof(long) == 8, "LP64 long");
_Static_assert(sizeof(int) == 4, "32-bit process ID");
_Static_assert(sizeof(uint64_t) == 8, "64-bit integer");
_Static_assert(__BYTE_ORDER__ == __ORDER_LITTLE_ENDIAN__, "little endian");
_Static_assert(sizeof(struct pcb) <= PAGE_SIZE, "PCB fits its allocated page");
_Static_assert(SYS_open == 4 && SYS_fork == 9 && SYS_execv == 24, "syscall ABI");
_Static_assert(TF_A0 == 9 && TF_A7 == 16 && TF_SEPC == 31, "trap ABI");

unsigned long aegis_review_pcb_size(void) { return sizeof(struct pcb); }
