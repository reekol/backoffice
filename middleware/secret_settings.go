package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// SecretSettings keeps secret setting values on the server. Admin JSON
// responses omit the value field for secret settings, and blank submissions
// from the intentionally empty edit field leave the stored value unchanged.
type SecretSettings struct{}

func (SecretSettings) Handle(r *web.Request, next web.Next) *web.Response {
	if isSettingsPath(r.URL.Path) && isUpdateMethod(r.Method) {
		if id, ok := settingsRecordID(r.URL.Path); ok {
			rows, err := model.Query[models.Setting]().WhereEq("id", id).Limit(1).Get(r)
			if err != nil {
				return web.Fail(fmt.Errorf("reading setting before update: %w", err))
			}
			if len(rows) > 0 && rows[0].IsSecret {
				storedValue := rows[0].Value
				r.Transform(func(key string, value any) any {
					if isValueInput(key) && isBlank(value) {
						return storedValue
					}
					return value
				})
			}
		}
	}

	res := next(r)
	if !isSettingsPath(r.URL.Path) || len(res.Body) == 0 ||
		!strings.Contains(strings.ToLower(res.Header.Get("Content-Type")), "json") {
		return res
	}

	var payload any
	if err := json.Unmarshal(res.Body, &payload); err != nil {
		// Do not pass an unparseable Settings JSON response through: it may
		// contain a secret value that this middleware could not inspect.
		return web.Abort(http.StatusInternalServerError)
	}
	if stripSecretValues(payload) {
		return res.WithBody(web.JSON(payload))
	}
	return res
}

func isSettingsPath(path string) bool {
	for _, part := range strings.Split(strings.Trim(path, "/"), "/") {
		if part == "settings" {
			return true
		}
	}
	return false
}

func isUpdateMethod(method string) bool {
	return method == http.MethodPut || method == http.MethodPatch || method == http.MethodPost
}

func settingsRecordID(path string) (int64, bool) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	for i, part := range parts {
		if part != "settings" || i+1 >= len(parts) {
			continue
		}
		id, err := strconv.ParseInt(parts[i+1], 10, 64)
		return id, err == nil
	}
	return 0, false
}

func isValueInput(key string) bool {
	return key == "value" || strings.HasSuffix(key, ".value")
}

func isBlank(value any) bool {
	if value == nil {
		return true
	}
	text, ok := value.(string)
	return ok && strings.TrimSpace(text) == ""
}

// stripSecretValues removes the value property from every secret Setting
// object in a Settings response. It works for list, detail and edit payloads.
func stripSecretValues(value any) bool {
	changed := false
	switch value := value.(type) {
	case map[string]any:
		if secret, ok := value["is_secret"].(bool); ok && secret {
			if _, exists := value["value"]; exists {
				delete(value, "value")
				changed = true
			}
		}
		for _, child := range value {
			if stripSecretValues(child) {
				changed = true
			}
		}
	case []any:
		for _, child := range value {
			if stripSecretValues(child) {
				changed = true
			}
		}
	}
	return changed
}
