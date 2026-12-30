#define _POSIX_C_SOURCE 200809L

#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/types.h>

static _Noreturn void ml_fail(const char *message) {
    fprintf(stderr, "runtime error: %s\n", message);
    exit(1);
}

void ml_print_int(int32_t value) {
    if (printf("%d\n", value) < 0) ml_fail("write failed");
}

void ml_print_bool(int32_t value) {
    if (puts(value == 0 ? "false" : "true") == EOF) ml_fail("write failed");
}

void ml_print_string(const char *value) {
    if (puts(value) == EOF) ml_fail("write failed");
}

static int ml_space(unsigned char value) {
    return value == ' ' || value == '\t' || value == '\n' ||
           value == '\r' || value == '\f' || value == '\v';
}

int32_t ml_input_int(void) {
    if (fflush(stdout) == EOF) ml_fail("flush failed");
    char *line = NULL;
    size_t capacity = 0;
    ssize_t length = getline(&line, &capacity, stdin);
    if (length < 0) {
        free(line);
        ml_fail("expected an integer line");
    }
    if (memchr(line, '\0', (size_t)length) != NULL) {
        free(line);
        ml_fail("invalid integer input");
    }

    size_t start = 0;
    size_t end = (size_t)length;
    while (start < end && ml_space((unsigned char)line[start])) start++;
    while (end > start && ml_space((unsigned char)line[end - 1])) end--;
    int negative = 0;
    if (start < end && (line[start] == '+' || line[start] == '-')) {
        negative = line[start] == '-';
        start++;
    }
    if (start == end) {
        free(line);
        ml_fail("invalid integer input");
    }

    uint64_t magnitude = 0;
    uint64_t limit = negative ? UINT64_C(2147483648) : UINT64_C(2147483647);
    for (size_t index = start; index < end; index++) {
        unsigned char current = (unsigned char)line[index];
        if (current < '0' || current > '9') {
            free(line);
            ml_fail("invalid integer input");
        }
        unsigned digit = (unsigned)(current - '0');
        if (magnitude > (limit - digit) / 10) {
            free(line);
            ml_fail("integer input is outside the 32-bit range");
        }
        magnitude = magnitude * 10 + digit;
    }
    free(line);
    if (negative && magnitude == UINT64_C(2147483648)) return INT32_MIN;
    return negative ? -(int32_t)magnitude : (int32_t)magnitude;
}

_Noreturn void ml_arithmetic_error(int32_t code) {
    ml_fail(code == 1 ? "division by zero" : "signed division overflow");
}
