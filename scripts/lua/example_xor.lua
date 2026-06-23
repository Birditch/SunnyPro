-- ============================================================================
-- SunnyPro 解密脚本示例:XOR
-- 放在 <软件根目录>/scripts/lua/ 下,软件会在每次拉取时自动重新读取。
-- 合规提醒:仅用于你有权调试的自有/授权应用,勿用于绕过第三方授权。
-- ============================================================================

-- 可选:展示名称与说明(不写则用文件名)
name = "XOR 0x5A 示例"
desc = "演示:对数据逐字节异或 0x5A 进行解密(可用于 HTTP响应/TCP/UDP)"

-- 必需:decrypt(ctx) -> string
--   ctx.data       : string,原始字节(请求体/响应体/TCP/UDP 数据)
--   ctx.protocol   : "http" | "tcp" | "udp" | "ws"
--   ctx.direction  : "up"(客户端->服务端) | "down"(服务端->客户端)
--   ctx.url, ctx.host : 便于按目标判断
-- 返回解密后的字符串;返回 nil 或 error() 表示失败(该脚本会被标红/不可选)。
--
-- 注入的辅助库 sn.*(由引擎提供):
--   sn.xor(data, key)      逐字节异或(key 为字符串,循环使用)
--   sn.b64dec/b64enc(s)    Base64 解码/编码
--   sn.hexdec/hexenc(s)    Hex 解码/编码
--   sn.gunzip(s)           gzip 解压
function decrypt(ctx)
  -- 只处理响应方向作为演示;其余原样返回
  if ctx.direction ~= "down" then
    return ctx.data
  end
  return sn.xor(ctx.data, "\90") -- 0x5A
end
