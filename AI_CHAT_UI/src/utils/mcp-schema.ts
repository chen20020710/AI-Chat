/**
 * MCP 工具 inputSchema 辅助函数。
 *
 * 这些函数只依赖 JSON Schema 的标准结构（type / properties / default / enum / required / description），
 * 适用于标准 JSON Schema 以及 MCP tool 的 inputSchema。
 */

const MESSAGE_KEY_CANDIDATES = [
  'message',
  'messages',
  'query',
  'question',
  'content',
  'prompt',
  'text',
  'input',
  'user_input',
  'userMessage',
  'user_message',
]

const TEXT_AREA_HINT_KEYWORDS = ['描述', '内容', '详情', '说明', '正文', '输出', '文本', 'description', 'content', 'details', 'detail']

function isRecord(value: unknown): value is Record<string, any> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

/** 从 JSON Schema 的 properties 里提取所有参数名列表（保持定义顺序） */
export function extractSchemaParamNames(inputSchema?: Record<string, any>): string[] {
  if (!isRecord(inputSchema)) return []
  const properties = inputSchema.properties
  if (!isRecord(properties)) return []
  return Object.keys(properties)
}

/** 智能猜"消息入口"参数名。
 * 优先匹配 message/query/question/content/prompt 等，
 * 其次挑第一个 string 类型 property，
 * 最后回退到第一个 property key。
 * 如果 schema 里什么都没有返回空字符串。
 */
export function guessMessageParamName(inputSchema?: Record<string, any>): string {
  if (!isRecord(inputSchema)) return ''
  const properties = inputSchema.properties
  if (!isRecord(properties)) return ''

  const allKeys = Object.keys(properties)
  if (allKeys.length === 0) return ''

  // 第一优先级：候选名单里出现的 key（不区分大小写）
  const lowerCandidates = new Set(MESSAGE_KEY_CANDIDATES.map((k) => k.toLowerCase()))
  for (const key of allKeys) {
    if (lowerCandidates.has(key.toLowerCase())) return key
  }

  // 第二优先级：挑第一个 string 类型 property
  for (const key of allKeys) {
    const prop = properties[key]
    if (isRecord(prop)) {
      if (prop.type === 'string') return key
      if (Array.isArray(prop.type) && prop.type.includes('string')) return key
    }
  }

  // 最后兜底：第一个 property
  return allKeys[0]
}

/** 给定一个 property，判断是否应该用 textarea 渲染（内容较长的情况）。 */
export function shouldUseTextarea(property: Record<string, any> | undefined): boolean {
  if (!isRecord(property)) return false
  if (property.format === 'textarea') return true
  const description = typeof property.description === 'string' ? property.description.toLowerCase() : ''
  const upperDescription = typeof property.description === 'string' ? property.description : ''
  for (const keyword of TEXT_AREA_HINT_KEYWORDS) {
    const low = keyword.toLowerCase()
    if (description.includes(low) || upperDescription.includes(keyword)) return true
  }
  return false
}

/** 字段 widget 类型（前端渲染用） */
export type SchemaWidget = 'text' | 'textarea' | 'number' | 'boolean' | 'enum' | 'array-json' | 'object-json' | 'unknown'

export interface SchemaFieldDef {
  key: string
  label: string
  type: string               // 原始 JSON Schema type（string / number / integer / boolean / array / object）
  widget: SchemaWidget       // 前端决定怎么渲染
  description: string
  required: boolean
  defaultValue: any
  enumOptions: string[]      // enum widget 的选项
  placeholder: string
}

/** 根据 JSON Schema 生成前端字段定义列表 */
export function buildSchemaFieldList(inputSchema?: Record<string, any>): SchemaFieldDef[] {
  if (!isRecord(inputSchema)) return []
  const properties = inputSchema.properties
  if (!isRecord(properties)) return []
  const required = new Set<string>(Array.isArray(inputSchema.required) ? inputSchema.required : [])
  const fields: SchemaFieldDef[] = []

  for (const [key, rawProp] of Object.entries(properties)) {
    const prop = isRecord(rawProp) ? rawProp : {}
    const rawType = Array.isArray(prop.type) ? prop.type[0] : (prop.type ?? 'string')
    const description = typeof prop.description === 'string' ? prop.description : ''
    let widget: SchemaWidget = 'unknown'
    let enumOptions: string[] = []
    let placeholder = description

    if (Array.isArray(prop.enum) && prop.enum.length > 0) {
      widget = 'enum'
      enumOptions = prop.enum.map((v: any) => String(v))
      placeholder = `请选择 ${description || key}`
    } else if (rawType === 'boolean') {
      widget = 'boolean'
      placeholder = ''
    } else if (rawType === 'number' || rawType === 'integer') {
      widget = 'number'
      placeholder = description || `请输入 ${key}`
    } else if (rawType === 'array') {
      widget = 'array-json'
      placeholder = `JSON 数组，例如 [\\"value1\\", \\"value2\\"] 或 \\"startpage\\"（字符串也可）`
    } else if (rawType === 'object') {
      widget = 'object-json'
      placeholder = `JSON 对象`
    } else {
      // string（默认）
      widget = shouldUseTextarea(prop) ? 'textarea' : 'text'
      placeholder = description || `请输入 ${key}`
    }

    fields.push({
      key,
      label: description ? `${description}（${key}）` : key,
      type: rawType,
      widget,
      description,
      required: required.has(key),
      defaultValue: prop.default,
      enumOptions,
      placeholder,
    })
  }
  return fields
}

/** 根据字段列表构造初始值对象 */
export function initSchemaValues(fields: SchemaFieldDef[]): Record<string, any> {
  const values: Record<string, any> = {}
  for (const field of fields) {
    if (field.defaultValue !== undefined) {
      values[field.key] = field.defaultValue
      continue
    }
    switch (field.widget) {
      case 'boolean': values[field.key] = false; break
      case 'number': values[field.key] = ''; break
      case 'enum': values[field.key] = field.enumOptions[0] ?? ''; break
      default: values[field.key] = ''
    }
  }
  return values
}

/** 把表单值转成 MCP dispatch args（处理 array/object 的 JSON 解析） */
export function normalizeSchemaValues(fields: SchemaFieldDef[], rawValues: Record<string, any>): Record<string, any> {
  const out: Record<string, any> = {}
  for (const field of fields) {
    const raw = rawValues[field.key]
    // 用户完全没填就跳过（不传）
    if (raw === '' || raw === undefined || raw === null) continue
    switch (field.widget) {
      case 'number': {
        const n = Number(raw)
        if (!Number.isNaN(n)) out[field.key] = n
        break
      }
      case 'boolean': {
        out[field.key] = Boolean(raw)
        break
      }
      case 'array-json':
      case 'object-json': {
        // 尝试 JSON.parse；失败就保留为字符串
        if (typeof raw === 'string') {
          try { out[field.key] = JSON.parse(raw) } catch { out[field.key] = raw }
        } else {
          out[field.key] = raw
        }
        break
      }
      default: out[field.key] = String(raw)
    }
  }
  return out
}
