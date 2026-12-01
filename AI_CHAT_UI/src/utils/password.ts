/** 按 UTF-8 字节数校验密码，与服务端 8–72 字节约束保持一致。 */
export function getPasswordByteLength(password: string): number {
  let length = 0
  for (const character of password) {
    const codePoint = character.codePointAt(0) || 0
    if (codePoint <= 0x7f) length += 1
    else if (codePoint <= 0x7ff) length += 2
    else if (codePoint <= 0xffff) length += 3
    else length += 4
  }
  return length
}

export function validatePassword(password: string): string {
  if (!password) return '请输入密码'
  const byteLength = getPasswordByteLength(password)
  if (byteLength < 8) return '密码至少需要 8 个字节'
  if (byteLength > 72) return '密码不能超过 72 个字节'
  return ''
}