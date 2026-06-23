// [SunnyPro compat patch] Target a modern Windows SDK level so that the
// system <iphlpapi.h>/<tcpmib.h> headers provide MIB_TCPROW2 / MIB_TCPTABLE2 /
// PMIB_TCPTABLE2 and the GetTcpTable2 prototype themselves. The original code
// hand-declared these because the (now abandoned) TDM-GCC 10.3.0 headers did
// not expose them; modern mingw-w64 does, which made the hand declarations
// collide. We keep only the dynamic-load function-pointer typedefs and give the
// GetTcpTable2 one a non-conflicting name (PFN_GetTcpTable2). No behavior change.
#ifndef _WIN32_WINNT
#define _WIN32_WINNT 0x0A00
#endif
#include <windows.h>
#include <iphlpapi.h>
#include <stdio.h>

// 定义 GETEXTENDEDTABLE 函数指针类型
typedef DWORD(WINAPI* GETEXTENDEDTABLE)(PVOID, PDWORD, BOOL, ULONG, TCP_TABLE_CLASS, ULONG);

// 定义 SETTCPENTRY 函数指针类型
typedef DWORD(WINAPI* SETTCPENTRY)(PMIB_TCPROW);

// 定义 GetTcpTable2 函数指针类型(动态加载用,改名避免与系统头文件中的函数声明冲突)
typedef DWORD (WINAPI * PFN_GetTcpTable2)(PMIB_TCPTABLE2 TcpTable, PULONG SizePointer, BOOL Order);

// 关闭 TCP 连接初始化
void closeTcpConnectionInit();

// 根据 PID 关闭 TCP 连接
void closeTcpConnectionByPid(DWORD pid, DWORD ulAf);

// 获取指定 TCP 地址和端口的 PID
int getTcpInfoPID(char* Addr, int SunnyProt);

/* IsPortListening 判断指定 TCP 端口是否在当前机器上处于 LISTEN 状态
 * 返回 1 表示有 LISTEN 套接字
 * 返回 0 表示未监听或查询失败
 */
int IsPortListening(int port);
