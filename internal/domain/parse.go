package domain

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// Parse checks a UTF-8 JSON dataset and returns a normalized copy.
// Unknown top-level fields are ignored so a later file format can grow
// without breaking the current importer.
func Parse(raw []byte) (Dataset, error) {
	trimmed := bytes.TrimPrefix(bytes.TrimSpace(raw), []byte{0xEF, 0xBB, 0xBF})
	trimmed = bytes.TrimSpace(trimmed)
	if len(trimmed) == 0 {
		return Dataset{}, &ValidationError{Reason: "Файл пуст"}
	}
	if trimmed[0] != '{' {
		return Dataset{}, &ValidationError{Reason: "Ожидается JSON-объект с полями stock и requests"}
	}

	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	var payload map[string]json.RawMessage
	if err := dec.Decode(&payload); err != nil {
		return Dataset{}, &ValidationError{Reason: "Файл не является корректным JSON: " + jsonHint(err)}
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return Dataset{}, &ValidationError{Reason: "В файле несколько JSON-значений, ожидается один объект"}
	}

	stockRaw, ok := payload["stock"]
	warehouseRaw, multi := payload["warehouses"]
	if multi && ok {
		return Dataset{}, &ValidationError{Reason: "Укажите либо stock, либо warehouses"}
	}
	if !multi && (!ok || bytes.Equal(bytes.TrimSpace(stockRaw), []byte("null"))) {
		return Dataset{}, &ValidationError{Reason: "В файле нет объекта stock с остатками"}
	}
	requestsRaw, ok := payload["requests"]
	if !ok || bytes.Equal(bytes.TrimSpace(requestsRaw), []byte("null")) {
		return Dataset{}, &ValidationError{Reason: "В файле нет массива requests с заявками"}
	}

	var stock map[string]int
	var stockOrder []string
	var warehouses WarehouseStock
	var err error
	if multi {
		warehouses, stock, stockOrder, err = parseWarehouses(warehouseRaw)
	} else {
		stock, stockOrder, err = parseStock(stockRaw)
	}
	if err != nil {
		return Dataset{}, err
	}
	requests, err := parseRequests(requestsRaw, warehouses)
	if err != nil {
		return Dataset{}, err
	}
	withStatus := 0
	for _, req := range requests {
		if req.HasStatus {
			withStatus++
		}
	}
	if withStatus > 0 && withStatus < len(requests) {
		return Dataset{}, &ValidationError{Reason: "Статус должен быть указан у каждой заявки или ни у одной"}
	}
	restore := withStatus > 0
	if restore {
		if err := reservedFits(stock, requests); err != nil {
			return Dataset{}, err
		}
	}
	return Dataset{Warehouses: warehouses, Stock: stock, StockOrder: stockOrder, Requests: requests, Restore: restore}, nil
}

func parseStock(raw json.RawMessage) (map[string]int, []string, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		return nil, nil, &ValidationError{Reason: "Поле stock должно быть объектом с целыми остатками"}
	}
	out := map[string]int{}
	var order []string
	for dec.More() {
		keyTok, err := dec.Token()
		code, ok := keyTok.(string)
		if err != nil || !ok || strings.TrimSpace(code) == "" {
			return nil, nil, &ValidationError{Reason: "В stock указан пустой код материала"}
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return nil, nil, &ValidationError{Reason: "Остаток " + code + " должен быть целым числом"}
		}
		n, err := parseStockQty(code, value)
		if err != nil {
			return nil, nil, err
		}
		if _, seen := out[code]; !seen {
			order = append(order, code)
		}
		out[code] = n
	}
	if _, err := dec.Token(); err != nil {
		return nil, nil, &ValidationError{Reason: "Поле stock должно быть объектом с целыми остатками"}
	}
	return out, order, nil
}

// parseStockQty accepts the input shape (a number) and the previous export
// shape ({"total","reserved","free"}). An object uses total, the full balance.
func parseStockQty(code string, raw json.RawMessage) (int, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return 0, &ValidationError{Reason: "Остаток " + code + " должен быть целым числом"}
	}
	var num json.Number
	if trimmed[0] == '{' {
		dec := json.NewDecoder(bytes.NewReader(trimmed))
		dec.UseNumber()
		var row map[string]json.Number
		if err := dec.Decode(&row); err != nil || row == nil {
			return 0, &ValidationError{Reason: "Остаток " + code + " должен быть целым числом"}
		}
		var ok bool
		num, ok = row["total"]
		if !ok {
			num, ok = row["free"]
		}
		if !ok {
			return 0, &ValidationError{Reason: "Остаток " + code + " должен быть целым числом"}
		}
	} else if err := json.Unmarshal(trimmed, &num); err != nil {
		return 0, &ValidationError{Reason: "Остаток " + code + " должен быть целым числом"}
	}
	n, err := wholeNumber(num)
	if err != nil {
		return 0, &ValidationError{Reason: "Остаток " + code + " должен быть целым числом"}
	}
	if n < 0 {
		return 0, &ValidationError{Reason: "Остаток " + code + " не может быть отрицательным"}
	}
	return n, nil
}

func reservedFits(stock map[string]int, requests []InputRequest) error {
	left := cloneMap(stock)
	for _, req := range requests {
		if req.Status != StatusReserved {
			continue
		}
		for code, qty := range req.Items {
			if qty > left[code] {
				return &ValidationError{Reason: "Резервы в файле превышают остаток " + code}
			}
			left[code] -= qty
		}
	}
	return nil
}

func parseRequests(raw json.RawMessage, warehouses WarehouseStock) ([]InputRequest, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var rows []json.RawMessage
	if err := dec.Decode(&rows); err != nil {
		return nil, &ValidationError{Reason: "Поле requests должно быть массивом заявок"}
	}
	out := make([]InputRequest, 0, len(rows))
	seen := make(map[string]struct{}, len(rows))
	for i, row := range rows {
		req, err := parseRequest(row, i+1, warehouses)
		if err != nil {
			return nil, err
		}
		if _, ok := seen[req.ID]; ok {
			return nil, &ValidationError{Reason: "Повторяющийся идентификатор заявки " + req.ID}
		}
		seen[req.ID] = struct{}{}
		out = append(out, req)
	}
	return out, nil
}

func parseRequest(raw json.RawMessage, index int, warehouses WarehouseStock) (InputRequest, error) {
	label := fmt.Sprintf("№%d", index)
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var obj map[string]json.RawMessage
	if err := dec.Decode(&obj); err != nil || obj == nil {
		return InputRequest{}, &ValidationError{Reason: "Заявка " + label + " должна быть объектом"}
	}

	id, err := parseID(obj["id"], label)
	if err != nil {
		return InputRequest{}, err
	}
	label = id

	priority, err := parsePriority(obj["priority"], label)
	if err != nil {
		return InputRequest{}, err
	}
	items, itemOrder, err := parseItems(obj["items"], label)
	if err != nil {
		return InputRequest{}, err
	}
	status, hasStatus, err := parseStatus(obj["status"], label)
	if err != nil {
		return InputRequest{}, err
	}
	var warehouse string
	if warehouses != nil {
		if err := json.Unmarshal(obj["warehouse"], &warehouse); err != nil || warehouses[warehouse] == nil {
			return InputRequest{}, &ValidationError{Reason: "У заявки " + id + " не указан известный склад выдачи"}
		}
		if hasStatus {
			return InputRequest{}, &ValidationError{Reason: "В многоскладском наборе статусы рассчитываются при загрузке"}
		}
	}
	return InputRequest{Warehouse: warehouse, ID: id, Priority: priority, Items: items, ItemOrder: itemOrder, Status: status, HasStatus: hasStatus}, nil
}

func parseStatus(raw json.RawMessage, id string) (Status, bool, error) {
	if len(bytes.TrimSpace(raw)) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return "", false, nil
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", false, &ValidationError{Reason: "Статус заявки " + id + " должен быть строкой"}
	}
	switch Status(value) {
	case StatusReserved, StatusWaiting, StatusCancelled:
		return Status(value), true, nil
	default:
		return "", false, &ValidationError{Reason: "Неизвестный статус заявки " + id}
	}
}

func parseID(raw json.RawMessage, label string) (string, error) {
	if len(bytes.TrimSpace(raw)) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return "", &ValidationError{Reason: "У заявки " + label + " не указан идентификатор"}
	}
	var id string
	if err := json.Unmarshal(raw, &id); err != nil {
		return "", &ValidationError{Reason: "Идентификатор заявки " + label + " должен быть строкой"}
	}
	if strings.TrimSpace(id) == "" {
		return "", &ValidationError{Reason: "У заявки " + label + " не указан идентификатор"}
	}
	return id, nil
}

func parsePriority(raw json.RawMessage, id string) (int, error) {
	if len(bytes.TrimSpace(raw)) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return 0, &ValidationError{Reason: "У заявки " + id + " не указан приоритет"}
	}
	var num json.Number
	if err := json.Unmarshal(raw, &num); err != nil {
		return 0, &ValidationError{Reason: "Приоритет заявки " + id + " должен быть целым числом больше нуля"}
	}
	n, err := wholeNumber(num)
	if err != nil || n <= 0 {
		return 0, &ValidationError{Reason: "Приоритет заявки " + id + " должен быть целым числом больше нуля"}
	}
	return n, nil
}

func parseItems(raw json.RawMessage, id string) (map[string]int, []string, error) {
	if len(bytes.TrimSpace(raw)) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil, nil, &ValidationError{Reason: "У заявки " + id + " не указан состав items"}
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		return nil, nil, &ValidationError{Reason: "Состав заявки " + id + " должен быть объектом код → количество"}
	}
	out := map[string]int{}
	var order []string
	for dec.More() {
		keyTok, err := dec.Token()
		code, ok := keyTok.(string)
		if err != nil || !ok || strings.TrimSpace(code) == "" {
			return nil, nil, &ValidationError{Reason: "В заявке " + id + " указан пустой код материала"}
		}
		var num json.Number
		if err := dec.Decode(&num); err != nil {
			return nil, nil, &ValidationError{Reason: "Количество материала " + code + " в заявке " + id + " должно быть целым числом больше нуля"}
		}
		n, err := wholeNumber(num)
		if err != nil || n <= 0 {
			return nil, nil, &ValidationError{Reason: "Количество материала " + code + " в заявке " + id + " должно быть целым числом больше нуля"}
		}
		if _, seen := out[code]; !seen {
			order = append(order, code)
		}
		out[code] = n
	}
	if _, err := dec.Token(); err != nil {
		return nil, nil, &ValidationError{Reason: "Состав заявки " + id + " должен быть объектом код → количество"}
	}
	if len(out) == 0 {
		return nil, nil, &ValidationError{Reason: "У заявки " + id + " не указан состав items"}
	}
	return out, order, nil
}

func wholeNumber(num json.Number) (int, error) {
	lit := strings.TrimSpace(num.String())
	if lit == "" || strings.ContainsAny(lit, ".eE") {
		return 0, errors.New("not an integer")
	}
	v, err := strconv.ParseInt(lit, 10, 64)
	if err != nil || v > int64(math.MaxInt) || v < math.MinInt {
		return 0, errors.New("not an integer")
	}
	return int(v), nil
}

func jsonHint(err error) string {
	var syn *json.SyntaxError
	if errors.As(err, &syn) {
		return fmt.Sprintf("синтаксическая ошибка на позиции %d", syn.Offset)
	}
	var typ *json.UnmarshalTypeError
	if errors.As(err, &typ) {
		if typ.Field != "" {
			return "поле " + typ.Field + " имеет неверный тип"
		}
		return "неверный тип значения"
	}
	return "проверьте содержимое файла"
}

//                  _\_.                  ._/_
//               .\'    ```-`\|    |/'-'''    `/.
//             .\'            \|  |/            `/.
//          \.\'               \||/               `/./
//         .'              ._._ || _._.              `.
//        ./             ./'  | || |  `\.             \.
//       /'            .'\ \  / /\ \  / /`.            `\
//      /|            /|  \ \/ /..\ \/ /  |\            |\
//      /|            /  /'   .\||/.   `\  \            |\
//       /|          /` .'.---.    .---.`. '\          |\
//        '/-/|--|-/'  / /     \  /     \ \  `\-|--|\-\`
//                    | /       \/       \ |
//                    | `.   ._()()_.   .' |
//                 _\_\|  `._\.    ./_.'  |/_/_
//             \_\`            \__/            '/_/
//           \`    ____     o   /\   o     ____    '/
//           =   .'`.   o    o /  \ o   o    .'`.   =
//           '/  |   `._____..'    `.._____.'   |  \`
//           -/        \                  /        \-
//            '/-       \       ..       /       -\`
//              '/     _.\      `'      /._     \`      PATRICK
//               '//-''   \     ||     /   ``-\\`
//                         \____/\____/
