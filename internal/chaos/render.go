package chaos

import (
	"bytes"
	"encoding/json"
	"strings"
)

// CodePlaceholder 是 fixture / override 响应体里可用的入参券码占位符。
// 渲染时替换成该 route 的 codeParam 从请求里取到的值（JSON 字符串转义后直接嵌在双引号内，
// 例如 "coupon_code": "{{code}}"）。
const CodePlaceholder = "{{code}}"

// RenderBody 用本次请求的选择结果渲染响应体占位符。
// 没有占位符时原样返回（同一底层数组，不复制）；有占位符时返回新切片，不改动入参。
func RenderBody(body []byte, sel Selection) []byte {
	if len(body) == 0 || !bytes.Contains(body, []byte(CodePlaceholder)) {
		return body
	}
	return bytes.ReplaceAll(body, []byte(CodePlaceholder), []byte(escapeJSONStringValue(sel.Code)))
}

// escapeJSONStringValue 把值编码成 JSON 字符串字面量后去掉首尾引号，
// 使占位符所在的字符串仍然合法：券码里带引号、反斜杠、换行或非 ASCII 都不会破坏 JSON。
// 不转义 HTML 字符（&、<、>），回显长链接时不至于变成 \u0026 噪声。
func escapeJSONStringValue(value string) string {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return ""
	}
	quoted := strings.TrimSuffix(buf.String(), "\n")
	if len(quoted) < 2 {
		return ""
	}
	return quoted[1 : len(quoted)-1]
}
