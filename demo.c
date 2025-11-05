#include <stdio.h>
#include <stdint.h>

int main() {
    printf("Starting medium loop...\n");

    volatile unsigned long long sum = 0;
    for (unsigned long long i = 0; i < 10000000ULL; i++) {
        sum += i;
    }

    printf("Loop done! Sum = %llu\n", sum);
    return 0;
}
