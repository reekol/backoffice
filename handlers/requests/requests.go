package requests

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type row struct {
	ID            int64     `db:"id"`
	ULID          string    `db:"ulid"`
	SessionULID   string    `db:"session_ulid"`
	EngineULID    string    `db:"engine_ulid"`
	Type          string    `db:"type"`
	Status        string    `db:"status"`
	EngineID      string    `db:"engine_id"`
	EndpointID    *int64    `db:"endpoint_id"`
	EndpointCRC32 string    `db:"endpoint_crc32"`
	IntegrationID *int64    `db:"integration_id"`
	JSON          string    `db:"json"`
	Headers       string    `db:"headers"`
	Timestamp     time.Time `db:"timestamp"`
}

type item struct {
	ID            int64               `json:"id"`
	ULID          string              `json:"ulid"`
	SessionULID   string              `json:"session_ulid"`
	EngineULID    string              `json:"engine_ulid"`
	EngineID      string              `json:"engine_id"`
	Type          string              `json:"type"`
	Status        string              `json:"status"`
	EndpointID    *int64              `json:"endpoint_id"`
	EndpointCRC32 string              `json:"endpoint_crc32"`
	IntegrationID *int64              `json:"integration_id"`
	JSON          json.RawMessage     `json:"json"`
	Headers       map[string][]string `json:"headers"`
	Timestamp     time.Time           `json:"timestamp"`
}

type pageResult struct {
	Data    []item `json:"data"`
	Page    int    `json:"page"`
	PerPage int    `json:"per_page"`
	Total   int    `json:"total"`
}

func newULID(now time.Time) (string, error) {
	var raw [16]byte
	ms := uint64(now.UnixMilli())
	raw[0] = byte(ms >> 40)
	raw[1] = byte(ms >> 32)
	raw[2] = byte(ms >> 24)
	raw[3] = byte(ms >> 16)
	raw[4] = byte(ms >> 8)
	raw[5] = byte(ms)
	if _, err := rand.Read(raw[6:]); err != nil {
		return "", err
	}
	const alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"
	value := new(big.Int).SetBytes(raw[:])
	encoded := make([]byte, 26)
	mask := big.NewInt(31)
	for i := len(encoded) - 1; i >= 0; i-- {
		digit := new(big.Int).And(value, mask).Int64()
		encoded[i] = alphabet[digit]
		value.Rsh(value, 5)
	}
	return string(encoded), nil
}

func requestType(raw []byte) string {
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(raw, &payload); err != nil {
		return ""
	}
	return jsonScalar(payload["type"])
}

func requestStatus(raw []byte) string {
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(raw, &payload); err != nil {
		return ""
	}
	return jsonScalar(payload["status"])
}

func requestSessionULID(raw []byte) string {
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(raw, &payload); err != nil {
		return ""
	}
	return jsonScalar(payload["session_ulid"])
}

func requestEngineULID(raw []byte) string {
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(raw, &payload); err != nil {
		return ""
	}
	return jsonScalar(payload["ulid"])
}

func requestEngineID(raw []byte) string {
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(raw, &payload); err != nil {
		return ""
	}
	var state map[string]json.RawMessage
	if err := json.Unmarshal(payload["state"], &state); err != nil {
		return ""
	}
	var engine map[string]json.RawMessage
	if err := json.Unmarshal(state["engine"], &engine); err != nil {
		return ""
	}
	return jsonScalar(engine["id"])
}

func requestEndpointCRC32(raw []byte) string {
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(raw, &payload); err != nil {
		return ""
	}
	return fmt.Sprintf("%08x", crc32.ChecksumIEEE([]byte(jsonScalar(payload["endpoint"]))))
}

func jsonScalar(value json.RawMessage) string {
	if len(value) == 0 || string(value) == "null" {
		return ""
	}
	var text string
	if err := json.Unmarshal(value, &text); err == nil {
		return text
	}
	return strings.TrimSpace(string(value))
}

func toItem(r row) item {
	var payload json.RawMessage
	if json.Valid([]byte(r.JSON)) {
		payload = json.RawMessage(r.JSON)
	} else {
		payload = json.RawMessage("null")
	}
	headers := map[string][]string{}
	_ = json.Unmarshal([]byte(r.Headers), &headers)
	if headers == nil {
		headers = map[string][]string{}
	}
	return item{ID: r.ID, ULID: r.ULID, SessionULID: r.SessionULID, EngineULID: r.EngineULID, EngineID: r.EngineID, Type: r.Type, Status: r.Status, EndpointID: r.EndpointID, EndpointCRC32: r.EndpointCRC32, IntegrationID: r.IntegrationID, JSON: payload, Headers: headers, Timestamp: r.Timestamp.UTC()}
}

// Store accepts any valid JSON value and records the original HTTP headers.
func Store(r *web.Request) *web.Response {
	body, err := r.JSON[json.RawMessage]()
	if err != nil {
		return web.Fail(err)
	}
	if len(body) == 0 || !json.Valid(body) {
		return jsonError(http.StatusBadRequest, "request body must contain valid JSON")
	}

	now := time.Now().UTC()
	id, err := newULID(now)
	if err != nil {
		return web.Fail(err)
	}
	headers, err := json.Marshal(r.Header)
	if err != nil {
		return web.Fail(err)
	}
	engineID := requestEngineID(body)
	sessionULID := requestSessionULID(body)
	engineULID := requestEngineULID(body)
	endpointCRC32 := requestEndpointCRC32(body)

	var integrationID *int64
	var endpointID *int64
	if endpointCRC32 != "" {
		endpoints, err := model.Query[models.Endpoint]().WhereEq("crc32", endpointCRC32).Limit(1).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		if len(endpoints) > 0 {
			endpointID = &endpoints[0].ID
			integrationID = &endpoints[0].IntegrationID
		}
	}

	record := models.Request{
		ULID: id, Type: requestType(body), Status: requestStatus(body),
		EngineID: engineID, SessionULID: sessionULID, EngineULID: engineULID, EndpointID: endpointID, EndpointCRC32: endpointCRC32, IntegrationID: integrationID,
		JSON: string(body), Headers: string(headers), Timestamp: now,
	}
	if err := model.Create(r, &record); err != nil {
		return web.Fail(err)
	}

	// Read the inserted row back so the response reflects the persisted record,
	// including database-generated values and resolved foreign keys.
	created, err := model.Query[models.Request]().
		WhereEq("ulid", record.ULID).
		Limit(1).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(created) == 0 {
		return web.Fail(fmt.Errorf("created request %q could not be read back", record.ULID))
	}
	return web.Created(toItem(row{
		ID: created[0].ID, ULID: created[0].ULID,
		SessionULID: created[0].SessionULID, EngineULID: created[0].EngineULID,
		Type: created[0].Type, Status: created[0].Status, EngineID: created[0].EngineID,
		EndpointID: created[0].EndpointID, EndpointCRC32: created[0].EndpointCRC32,
		IntegrationID: created[0].IntegrationID, JSON: created[0].JSON,
		Headers: created[0].Headers, Timestamp: created[0].Timestamp,
	}))
}

// Index returns requests newest-first. Optional from/to filters are RFC3339 timestamps.
func Index(r *web.Request) *web.Response {
	page := positiveInt(r.URL.Query().Get("page"), 1)
	perPage := positiveInt(r.URL.Query().Get("per_page"), 50)
	if perPage > 200 {
		perPage = 200
	}

	query := db.Table("requests")
	if raw := r.URL.Query().Get("from"); raw != "" {
		from, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return jsonError(http.StatusBadRequest, "from must be an RFC3339 timestamp")
		}
		query = query.Where("timestamp", ">=", from.UTC())
	}
	if raw := r.URL.Query().Get("to"); raw != "" {
		to, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return jsonError(http.StatusBadRequest, "to must be an RFC3339 timestamp")
		}
		query = query.Where("timestamp", "<=", to.UTC())
	}

	total, err := query.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := query.OrderByDesc("timestamp").OrderByDesc("id").ForPage(page, perPage).Get[row](r)
	if err != nil {
		return web.Fail(err)
	}
	data := make([]item, 0, len(rows))
	for _, record := range rows {
		data = append(data, toItem(record))
	}
	return web.JSON(pageResult{Data: data, Page: page, PerPage: perPage, Total: total})
}

func Show(r *web.Request) *web.Response {
	ulid := strings.ToUpper(strings.TrimSpace(r.PathValue("ulid")))
	rows, err := db.Table("requests").WhereEq("ulid", ulid).Limit(1).Get[row](r)
	if err != nil {
		return web.Fail(err)
	}
	if len(rows) == 0 {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Message: "request not found"})
	}
	return web.JSON(toItem(rows[0]))
}

func Destroy(r *web.Request) *web.Response {
	ulid := strings.ToUpper(strings.TrimSpace(r.PathValue("ulid")))
	rows, err := model.Query[models.Request]().WhereEq("ulid", ulid).Limit(1).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(rows) == 0 {
		return jsonError(http.StatusNotFound, "request not found")
	}
	if err := model.Delete(r, &rows[0]); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"deleted": true, "ulid": ulid})
}

func positiveInt(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return fallback
	}
	return n
}

func jsonError(status int, message string) *web.Response {
	return web.Fail(&web.Error{Status: status, Message: message})
}
