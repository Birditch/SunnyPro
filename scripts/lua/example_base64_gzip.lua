-- ============================================================================
-- SunnyPro 解密脚本示例:Base64 -> gzip
-- 演示一个常见组合:响应体是 Base64 编码、其内容为 gzip 压缩的明文。
-- ============================================================================
name = "Base64 + gzip 示例"
desc = "先 Base64 解码,再 gzip 解压(失败则原样返回)"

function decrypt(ctx)
  local raw = sn.b64dec(ctx.data)
  if raw == nil or #raw == 0 then
    return ctx.data -- 不是 Base64,原样返回
  end
  local plain = sn.gunzip(raw)
  if plain == nil then
    return raw -- 不是 gzip,返回 Base64 解码结果
  end
  return plain
end
