#include <windows.h>
#include <stdint.h>
#include <string.h>

#ifdef _M_IX86
#pragma comment(linker,"/export:PassThruOpen=_PassThruOpen@8")
#pragma comment(linker,"/export:PassThruClose=_PassThruClose@4")
#pragma comment(linker,"/export:PassThruReadVersion=_PassThruReadVersion@16")
#pragma comment(linker,"/export:PassThruIoctl=_PassThruIoctl@16")
#pragma comment(linker,"/export:PassThruConnect=_PassThruConnect@20")
#pragma comment(linker,"/export:PassThruDisconnect=_PassThruDisconnect@4")
#pragma comment(linker,"/export:PassThruStartMsgFilter=_PassThruStartMsgFilter@24")
#pragma comment(linker,"/export:PassThruWriteMsgs=_PassThruWriteMsgs@16")
#pragma comment(linker,"/export:PassThruReadMsgs=_PassThruReadMsgs@16")
#endif

typedef struct {
    uint32_t protocol, rx, flags, timestamp, size, extra;
    unsigned char data[4128];
} Message;

static unsigned char pid;
static int pending;
static int toyota;
static int extended_identity;
static int identity;
static int master_switch;
static unsigned char did_high, did_low;
static int scenario(const char *expected) {
    char value[32] = {0};
    GetEnvironmentVariableA("MYTOYOTA_FIXTURE_SCENARIO", value, sizeof(value));
    return strcmp(value, expected) == 0;
}

__declspec(dllexport) DWORD WINAPI PassThruOpen(void *name, DWORD *device) {
    if (scenario("open-error")) return 8;
    if (scenario("hang")) Sleep(INFINITE);
    *device = 1;
    return 0;
}
__declspec(dllexport) DWORD WINAPI PassThruClose(DWORD device) { return 0; }
__declspec(dllexport) DWORD WINAPI PassThruReadVersion(DWORD device, char *fw, char *dll, char *api) {
    strcpy_s(fw, 256, "Fixture firmware");
    strcpy_s(dll, 256, "Fixture driver");
    strcpy_s(api, 256, "04.04");
    return 0;
}
__declspec(dllexport) DWORD WINAPI PassThruIoctl(DWORD device, DWORD ioctl, void *in, DWORD *out) {
    if (ioctl != 3) return 1;
    *out = 12500;
    return 0;
}
__declspec(dllexport) DWORD WINAPI PassThruConnect(DWORD device, DWORD protocol, DWORD flags, DWORD baud, DWORD *channel) {
    if (protocol != 6 || baud != 500000) return 3;
    *channel = 2;
    return 0;
}
__declspec(dllexport) DWORD WINAPI PassThruDisconnect(DWORD channel) { return 0; }
__declspec(dllexport) DWORD WINAPI PassThruStartMsgFilter(DWORD ch, DWORD kind, Message *mask, Message *pattern, Message *flow, DWORD *id) {
    if (kind != 3) return 5;
    toyota = pattern->data[2] == 7 && pattern->data[3] == 8 && flow->data[2] == 7 && flow->data[3] == 0;
    master_switch = pattern->size == 5 && pattern->data[3] == 0x58 && pattern->data[4] == 0xec;
    extended_identity = pattern->size == 5 && pattern->data[3] == 0x58 && pattern->data[4] == 0x2a;
    if (extended_identity || master_switch) {
        if (flow->size != 5 || flow->data[3] != 0x50 || flow->data[4] != pattern->data[4] ||
            mask->size != 5 || mask->data[4] != 0xff ||
            mask->flags != 0xc0 || pattern->flags != 0xc0 || flow->flags != 0xc0) return 10;
        *id = 3;
        return 0;
    }
    if (!toyota && (pattern->data[3] != 0xe8 || flow->data[3] != 0xe0)) return 5;
    if (mask->flags != 0x40 || pattern->flags != 0x40 || flow->flags != 0x40 ||
        mask->size != 4 || pattern->size != 4 || flow->size != 4) return 10;
    *id = 3;
    return 0;
}
__declspec(dllexport) DWORD WINAPI PassThruWriteMsgs(DWORD ch, Message *message, DWORD *count, DWORD timeout) {
    if (master_switch) {
        if (*count != 1 || message->size != 7 || message->data[3] != 0x50 ||
            message->data[4] != 0xec || message->data[5] != 0x21 ||
            message->data[6] != 0xe2 || message->flags != 0xc0) return 10;
        pending = 1;
        return 0;
    }
    if (extended_identity || (toyota && message->data[5] == 0xf1)) {
        int offset = extended_identity ? 5 : 4;
        if (message->size != offset + 3 || message->data[3] != (extended_identity ? 0x50 : 0) ||
            message->data[offset] != 0x22 || message->data[offset + 1] != 0xf1 ||
            message->data[offset + 2] != 0x81 || (extended_identity && (message->data[4] != 0x2a || message->flags != 0xc0))) return 10;
        identity = 1; pending = 1; return 0;
    }
    if (toyota) {
        if (*count != 1 || message->size != 7 || message->data[2] != 7 ||
            message->data[3] != 0 || message->data[4] != 0x22) return 10;
        did_high = message->data[5];
        did_low = message->data[6];
        if (!((did_high == 1 && (did_low == 0 || did_low == 1 || did_low == 3)) ||
              ((did_high == 0x10 || did_high == 0x1f) && did_low == 0))) return 10;
        pending = 1;
        return 0;
    }
    if (*count != 1 || message->size != 6 || message->data[4] != 1) return 10;
    if (message->data[0] != 0 || message->data[1] != 0 ||
        message->data[2] != 7 || message->data[3] != 0xdf) return 10;
    pid = message->data[5];
    pending = 1;
    return 0;
}
__declspec(dllexport) DWORD WINAPI PassThruReadMsgs(DWORD ch, Message *message, DWORD *count, DWORD timeout) {
    *count = 0;
    if (scenario("read-error")) return 7;
    if (!pending || scenario("timeout")) {
        Sleep(timeout);
        return 16;
    }
    pending = 0;
    *count = 1;
    memset(message, 0, sizeof(*message));
    message->protocol = 6;
    message->data[2] = 7;
    if (master_switch) {
        message->data[3] = 0x58;
        message->data[4] = 0xec;
        message->data[5] = 0x61;
        message->data[6] = 0xe2;
        message->data[7] = 0x42;
        message->size = 8;
        message->rx = 0x80;
        return 0;
    }
    if (identity) {
        int offset = extended_identity ? 5 : 4;
        const char *cal = extended_identity ? "897BF6006000" : "8A2220A16000";
        message->data[3] = extended_identity ? 0x58 : 8;
        if (extended_identity) {message->data[4] = 0x2a;message->rx = 0x80;}
        message->data[offset] = 0x62;
        message->data[offset+1] = 0xf1;
        message->data[offset+2] = 0x81;
        memcpy(&message->data[offset+3],cal,12);
        message->size = offset+15;
        return 0;
    }
    if (toyota) {
        message->data[3] = 8;
        if (scenario("toyota-negative")) {
            message->data[4] = 0x7f;
            message->data[5] = 0x22;
            message->data[6] = 0x31;
            message->size = 7;
        } else {
            message->data[4] = 0x62;
            message->data[5] = did_high;
            message->data[6] = did_low;
            message->size = did_high == 1 && did_low == 3 ? 11 : 39;
            message->data[7] = 0xab;
        }
        return 0;
    }
    message->data[3] = 0xe8;
    message->data[4] = 0x41;
    message->data[5] = pid;
    message->size = pid == 0 ? 10 : 7;
    message->data[6] = pid == 0 ? 0x08 : 120;
    if (pid == 0) message->data[7] = 0x03; /* 0F and 10 */
    if (pid == 16) {
        message->size = 8;
        message->data[6] = 0x01;
        message->data[7] = 0x2C;
    }
    return 0;
}

