package auth

import "strings"

type MessageStore struct {
	messages map[string]map[string]string
}

func NewMessageStore() *MessageStore {
	store := &MessageStore{
		messages: make(map[string]map[string]string),
	}

	store.messages["en"] = map[string]string{
		"auth.invalid_credentials": "Invalid username or password",
		"auth.token_expired":       "Token has expired",
		"auth.token_invalid":       "Token is invalid",
		"auth.permission_denied":   "You do not have permission to perform this action",
		"auth.user_not_found":      "User not found",
		"auth.username_exists":     "Username already exists",
		"common.bad_request":       "Bad request",
		"common.not_found":         "Resource not found",
		"common.internal_error":    "Internal server error",
		"common.unauthorized":      "Unauthorized",
	}

	store.messages["zh"] = map[string]string{
		"auth.invalid_credentials": "用户名或密码错误",
		"auth.token_expired":       "令牌已过期",
		"auth.token_invalid":       "令牌无效",
		"auth.permission_denied":   "您没有权限执行此操作",
		"auth.user_not_found":      "用户不存在",
		"auth.username_exists":     "用户名已存在",
		"common.bad_request":       "请求参数错误",
		"common.not_found":         "资源不存在",
		"common.internal_error":    "服务器内部错误",
		"common.unauthorized":      "未授权",
	}

	return store
}

func (m *MessageStore) Get(lang, key string) string {
	if msgs, ok := m.messages[lang]; ok {
		if msg, ok := msgs[key]; ok {
			return msg
		}
	}
	if msgs, ok := m.messages["en"]; ok {
		if msg, ok := msgs[key]; ok {
			return msg
		}
	}
	return key
}

func LangFromHeader(header string) string {
	if header == "" {
		return "en"
	}
	parts := strings.Split(header, ",")
	for _, part := range parts {
		lang := strings.TrimSpace(strings.ToLower(part))
		lang = strings.Split(lang, ";")[0]
		lang = strings.TrimSpace(lang)
		if strings.HasPrefix(lang, "zh") {
			return "zh"
		}
	}
	return "en"
}
