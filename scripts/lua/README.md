# SunnyPro Lua 解密脚本

把 `.lua` 解密脚本放在 **`<软件根目录>/scripts/lua/`**(exe 同级的 `scripts/lua/`;开发时为仓库根 `scripts/lua/`)。
软件**每次拉取会话/查看内容时都会重新读取**这个目录,因此新增/修改脚本无需重启。

> ⚖️ 合规:解密脚本仅用于你**自有或获授权**的应用调试与安全研究。请勿用于绕过第三方授权或窃取数据。

## 脚本契约

每个脚本是一个解密器,必须定义全局函数 `decrypt(ctx)`:

```lua
name = "我的解密器"      -- 可选,用于界面显示(不写则用文件名)
desc = "一句话说明"       -- 可选

function decrypt(ctx)
  -- ctx.data       string  原始字节(请求体/响应体/TCP/UDP 数据)
  -- ctx.protocol   string  "http" | "tcp" | "udp" | "ws"
  -- ctx.direction  string  "up"(客户端->服务端) | "down"(服务端->客户端)
  -- ctx.url        string  请求 URL(http/ws)
  -- ctx.host       string  目标 host
  return ctx.data        -- 返回解密后的字符串;返回 nil 或 error(...) 视为失败
end
```

- 返回**解密后的字符串(字节)**用于展示。
- 返回 `nil`、抛 `error(...)`、或脚本本身语法/加载错误 → 该脚本在选择列表中**标红且不可选中**,并提示一次错误原因。

## 内置辅助库 `sn.*`

引擎在每次执行前注入下列函数(纯字节安全):

| 函数 | 说明 |
|---|---|
| `sn.xor(data, key)` | 逐字节异或,`key` 为字符串(循环使用) |
| `sn.b64dec(s)` / `sn.b64enc(s)` | Base64 解码 / 编码(解码失败返回 nil) |
| `sn.hexdec(s)` / `sn.hexenc(s)` | Hex 解码 / 编码 |
| `sn.gunzip(s)` / `sn.inflate(s)` | gzip / zlib(deflate)解压(失败返回 nil) |

## 解密方式选择

- **内置解密(默认)**:不调用脚本,按内容自动处理(gzip/br/deflate 等已由抓包内核解码),原样/格式化展示。
- **Lua 脚本**:在详情面板的"解密方式"下拉中选择某个脚本,对当前内容应用 `decrypt`。可在设置中指定默认解密方式。

适用范围:**HTTP 响应、TCP、UDP、WS** 的数据展示。

## 示例

- [`example_xor.lua`](example_xor.lua) — XOR 0x5A
- [`example_base64_gzip.lua`](example_base64_gzip.lua) — Base64 -> gzip
