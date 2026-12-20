package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"hash/crc32"
	"io"
	"log"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	"json-storage/internal/config"
	"json-storage/internal/model"
	"json-storage/internal/realtime"
	"json-storage/internal/repository"
)

type RequestHandler struct {
	repo repository.RequestRepository
	cfg  config.Config
	hub  *realtime.Hub
}

func NewRequestHandler(repo repository.RequestRepository, cfg config.Config, hub *realtime.Hub) *RequestHandler {
	return &RequestHandler{repo: repo, cfg: cfg, hub: hub}
}

func (h *RequestHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/requests", h.create)
	mux.HandleFunc("GET /api/requests", h.list)
	mux.HandleFunc("GET /api/requests/{ulid}", h.get)
	mux.HandleFunc("DELETE /api/requests/{ulid}", h.delete)
	mux.HandleFunc("GET /api/stats", h.stats)
}

func (h *RequestHandler) create(w http.ResponseWriter, r *http.Request) {
	body := http.MaxBytesReader(w, r.Body, h.cfg.MaxBodyBytes)
	payload, err := io.ReadAll(body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "request body exceeds configured limit")
			return
		}
		writeError(w, http.StatusBadRequest, "unable to read request body")
		return
	}
	payload = bytes.TrimSpace(payload)
	if len(payload) == 0 || !json.Valid(payload) {
		writeError(w, http.StatusBadRequest, "request body must contain one valid JSON value")
		return
	}

	// Decode once more to reject trailing JSON values while retaining the original bytes.
	decoder := json.NewDecoder(bytes.NewReader(payload))
	var value json.RawMessage
	if err := decoder.Decode(&value); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "request body must contain exactly one JSON value")
		return
	}

	headers, err := json.Marshal(redactHeaders(r.Header, h.cfg.RedactedHeaders))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "unable to encode request headers")
		return
	}
	requestULID, err := buildRequestULID(ulid.Make().String(), payload)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	endpointCRC32, err := buildEndpointCRC32(payload)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	record := model.Request{
		ULID:          requestULID,
		EndpointCrc32: endpointCRC32,
		JSON:          datatypes.JSON(payload),
		Headers:       datatypes.JSON(headers),
		Timestamp:     time.Now().UTC(),
	}
	stat, err := buildStat(payload, endpointCRC32, record.Timestamp)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.repo.Create(r.Context(), &record, stat); err != nil {
		log.Printf("store request failed (ulid=%q endpointCrc32=%d): %v", record.ULID, record.EndpointCrc32, err)
		writeError(w, http.StatusInternalServerError, "unable to store request")
		return
	}
	if h.hub != nil {
		h.hub.PublishRequest(record)
	}
	writeJSON(w, http.StatusCreated, record)
}

func (h *RequestHandler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit := h.cfg.DefaultPageSize
	if raw := q.Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			writeError(w, http.StatusBadRequest, "limit must be a positive integer")
			return
		}
		limit = parsed
	}
	if limit > h.cfg.MaxPageSize {
		limit = h.cfg.MaxPageSize
	}
	offset := 0
	if raw := q.Get("offset"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 {
			writeError(w, http.StatusBadRequest, "offset must be a non-negative integer")
			return
		}
		offset = parsed
	}
	since, err := parseTime(q.Get("since"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "since must be an RFC3339 timestamp")
		return
	}
	until, err := parseTime(q.Get("until"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "until must be an RFC3339 timestamp")
		return
	}
	if since != nil && until != nil && since.After(*until) {
		writeError(w, http.StatusBadRequest, "since must not be after until")
		return
	}

	ulidSearch := strings.TrimSpace(q.Get("ulid"))
	if len(ulidSearch) > 255 {
		writeError(w, http.StatusBadRequest, "ulid search must be at most 255 characters")
		return
	}
	items, total, err := h.repo.List(r.Context(), limit, offset, since, until, ulidSearch)
	if err != nil {
		log.Printf("list requests failed (limit=%d offset=%d ulid=%q): %v", limit, offset, ulidSearch, err)
		writeError(w, http.StatusInternalServerError, "unable to list requests")
		return
	}
	if items == nil {
		items = []model.Request{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items, "total": total, "limit": limit, "offset": offset,
	})
}

func (h *RequestHandler) stats(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.ListStats(r.Context())
	if err != nil {
		log.Printf("list stats failed: %v", err)
		writeError(w, http.StatusInternalServerError, "unable to list stats")
		return
	}
	if items == nil {
		items = []model.Stat{}
	}
	for i := range items {
		items[i].RTP = calculateRTP(items[i].TotalWin, items[i].TotalBet)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

// RTP is the aggregate return-to-player percentage: total win / total bet * 100.
// Return an em dash when no valid bet amount has been accumulated.
func calculateRTP(totalWin, totalBet string) string {
	bet, ok := new(big.Rat).SetString(totalBet)
	if !ok || bet.Sign() <= 0 {
		return "—"
	}
	win, ok := new(big.Rat).SetString(totalWin)
	if !ok {
		return "—"
	}
	percentage := new(big.Rat).Quo(win, bet)
	percentage.Mul(percentage, big.NewRat(100, 1))
	return percentage.FloatString(2) + "%"
}

// buildStat extracts the aggregation key and monetary deltas from a request payload.
// Missing fields default to an empty name or zero amount.
func buildStat(payload []byte, endpointCRC32 uint32, timestamp time.Time) (*model.Stat, error) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(payload, &object); err != nil || object == nil {
		return nil, nil
	}
	// Only successful transactions with a numeric JSON status exactly equal
	// to 1 contribute to statistics. Quoted strings (for example "1"), missing
	// statuses, and all other values are stored as requests but not aggregated.
	rawStatus, hasStatus := object["status"]
	if !hasStatus {
		return nil, nil
	}
	statusToken := strings.TrimSpace(string(rawStatus))
	if statusToken == "" || statusToken[0] == '"' {
		return nil, nil
	}
	status, validStatus := parseDecimalJSON(rawStatus)
	if !validStatus || status.Cmp(big.NewRat(1, 1)) != 0 {
		return nil, nil
	}

	stat := &model.Stat{EndpointCrc32: endpointCRC32, Period: timestamp.UTC().Format("2006-01"), Deposits: "0", Withdrawals: "0", TotalBet: "0", TotalWin: "0"}

	// Statistics fields are optional metadata. Their absence or an unexpected
	// representation must never reject an otherwise valid transaction.
	if rawState, ok := object["state"]; ok {
		var state map[string]json.RawMessage
		if json.Unmarshal(rawState, &state) == nil {
			if rawEngine, ok := state["engine"]; ok {
				var engine map[string]json.RawMessage
				if json.Unmarshal(rawEngine, &engine) == nil {
					if rawID, ok := engine["id"]; ok {
						_ = json.Unmarshal(rawID, &stat.Name)
					}
				}
			}
		}
	}

	for key, target := range map[string]*string{"deposit_eur": &stat.Deposits, "withdraw_eur": &stat.Withdrawals} {
		if raw, ok := object[key]; ok {
			if amount, valid := parseDecimalJSON(raw); valid {
				*target = amount.RatStringDecimal()
			}
		}
	}

	// Game totals are nested under state.engine.game in the incoming payload.
	if rawState, ok := object["state"]; ok {
		var state map[string]json.RawMessage
		if json.Unmarshal(rawState, &state) == nil {
			var engine map[string]json.RawMessage
			if json.Unmarshal(state["engine"], &engine) == nil {
				var game map[string]json.RawMessage
				if json.Unmarshal(engine["game"], &game) == nil {
					for key, target := range map[string]*string{"total_bet": &stat.TotalBet, "total_win": &stat.TotalWin} {
						if raw, ok := game[key]; ok {
							if amount, valid := parseDecimalJSON(raw); valid {
								*target = amount.RatStringDecimal()
							}
						}
					}
				}
			}
		}
	}
	return stat, nil
}

// decimalAmount wraps an exact rational parsed from a JSON number or numeric string.
type decimalAmount struct{ *big.Rat }

func parseDecimalJSON(raw json.RawMessage) (decimalAmount, bool) {
	value := strings.TrimSpace(string(raw))
	if value == "" || value == "null" {
		return decimalAmount{}, false
	}
	if len(value) > 0 && value[0] == '"' {
		var text string
		if json.Unmarshal(raw, &text) != nil {
			return decimalAmount{}, false
		}
		value = strings.TrimSpace(text)
	}
	r, ok := new(big.Rat).SetString(value)
	if !ok {
		return decimalAmount{}, false
	}
	return decimalAmount{r}, true
}

// RatStringDecimal emits an exact finite base-10 representation. JSON decimal
// inputs have denominators containing only factors 2 and 5, so their sums do too.
func (a decimalAmount) RatStringDecimal() string {
	if a.Rat == nil || a.Sign() == 0 {
		return "0"
	}
	den := new(big.Int).Set(a.Denom())
	two, five := big.NewInt(2), big.NewInt(5)
	rem := new(big.Int)
	twos, fives := 0, 0
	for {
		q := new(big.Int)
		q.QuoRem(den, two, rem)
		if rem.Sign() != 0 {
			break
		}
		den = q
		twos++
	}
	for {
		q := new(big.Int)
		q.QuoRem(den, five, rem)
		if rem.Sign() != 0 {
			break
		}
		den = q
		fives++
	}
	scale := twos
	if fives > scale {
		scale = fives
	}
	result := a.FloatString(scale)
	if strings.Contains(result, ".") {
		result = strings.TrimRight(strings.TrimRight(result, "0"), ".")
	}
	if result == "-0" || result == "" {
		return "0"
	}
	return result
}

func (h *RequestHandler) get(w http.ResponseWriter, r *http.Request) {
	item, err := h.repo.GetByULID(r.Context(), r.PathValue("ulid"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "request not found")
		return
	}
	if err != nil {
		log.Printf("retrieve request failed (ulid=%q): %v", r.PathValue("ulid"), err)
		writeError(w, http.StatusInternalServerError, "unable to retrieve request")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *RequestHandler) delete(w http.ResponseWriter, r *http.Request) {
	err := h.repo.Delete(r.Context(), r.PathValue("ulid"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "request not found")
		return
	}
	if err != nil {
		log.Printf("delete request failed (ulid=%q): %v", r.PathValue("ulid"), err)
		writeError(w, http.StatusInternalServerError, "unable to delete request")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// buildEndpointCRC32 returns the IEEE CRC32 of the top-level string "endpoint".
// Missing or empty endpoint values are stored as zero.
func buildEndpointCRC32(payload []byte) (uint32, error) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(payload, &object); err != nil || object == nil {
		return 0, nil
	}
	raw, exists := object["endpoint"]
	if !exists {
		return 0, nil
	}
	var endpoint string
	if err := json.Unmarshal(raw, &endpoint); err != nil {
		return 0, errors.New(`payload field "endpoint" must be a string`)
	}
	if endpoint == "" {
		return 0, nil
	}
	return crc32.ChecksumIEEE([]byte(endpoint)), nil
}

// buildRequestULID appends a top-level string "ulid" from the JSON payload
// to the server-generated ULID. The payload itself remains unchanged.
func buildRequestULID(base string, payload []byte) (string, error) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(payload, &object); err != nil || object == nil {
		return base, nil // Non-object JSON values have no payload ULID.
	}
	raw, exists := object["ulid"]
	if !exists {
		return base, nil
	}
	var payloadULID string
	if err := json.Unmarshal(raw, &payloadULID); err != nil {
		return "", errors.New(`payload field "ulid" must be a string`)
	}
	payloadULID = strings.TrimSpace(payloadULID)
	if payloadULID == "" {
		return base, nil
	}
	combined := base + "." + payloadULID
	if len(combined) > 255 {
		return "", errors.New(`combined ULID must not exceed 255 bytes`)
	}
	return combined, nil
}

func parseTime(value string) (*time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, err
	}
	parsed = parsed.UTC()
	return &parsed, nil
}

func redactHeaders(source http.Header, redacted map[string]struct{}) map[string][]string {
	result := make(map[string][]string, len(source))
	for name, values := range source {
		if _, ok := redacted[strings.ToLower(name)]; ok {
			result[name] = []string{"[REDACTED]"}
			continue
		}
		copied := append([]string(nil), values...)
		result[name] = copied
	}
	return result
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
