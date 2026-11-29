package stdlib

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// SQLTable merepresentasikan satu tabel relasional dalam basis data SQL Garudaku.
type SQLTable struct {
	Name    string                   `json:"nama"`
	Columns []string                 `json:"kolom"`
	Rows    []map[string]interface{} `json:"baris"`
}

// SQLDatabase merepresentasikan instance basis data relasional mandiri.
type SQLDatabase struct {
	FilePath string               `json:"jalur"`
	Tables   map[string]*SQLTable `json:"tabel"`
	mu       sync.Mutex
}

var (
	sqlDBRegistry = make(map[int64]*SQLDatabase)
	sqlDBSeq      int64
	sqlDBMu       sync.Mutex
)

// OpenSQL membuka atau membuat instance basis data SQL mandiri.
func OpenSQL(path string) (int64, error) {
	db := &SQLDatabase{
		FilePath: path,
		Tables:   make(map[string]*SQLTable),
	}

	if path != ":memori:" && path != "" {
		if data, err := os.ReadFile(path); err == nil {
			var savedTables map[string]*SQLTable
			if jsonErr := json.Unmarshal(data, &savedTables); jsonErr == nil {
				db.Tables = savedTables
			}
		}
	}

	sqlDBMu.Lock()
	sqlDBSeq++
	id := sqlDBSeq
	sqlDBRegistry[id] = db
	sqlDBMu.Unlock()

	return id, nil
}

// ExecuteSQL mengeksekusi perintah SQL (CREATE, INSERT, UPDATE, DELETE, DROP).
func ExecuteSQL(handle int64, query string, bindArgs ...interface{}) (int64, error) {
	sqlDBMu.Lock()
	db, exists := sqlDBRegistry[handle]
	sqlDBMu.Unlock()
	if !exists {
		return int64(0), fmt.Errorf("koneksi basis data SQL dengan handle %d tidak ditemukan", handle)
	}

	db.mu.Lock()
	defer db.mu.Unlock()

	query = bindSQLPlaceholders(query, bindArgs)
	affected, err := executeSQLCommand(db, query)
	if err != nil {
		return int64(0), err
	}

	if db.FilePath != ":memori:" && db.FilePath != "" {
		saveSQLToDisk(db)
	}

	return affected, nil
}

// QuerySQL mengeksekusi kueri SELECT dan mengembalikan baris data map.
func QuerySQL(handle int64, query string, bindArgs ...interface{}) ([]map[string]interface{}, error) {
	sqlDBMu.Lock()
	db, exists := sqlDBRegistry[handle]
	sqlDBMu.Unlock()
	if !exists {
		return nil, fmt.Errorf("koneksi basis data SQL dengan handle %d tidak ditemukan", handle)
	}

	db.mu.Lock()
	defer db.mu.Unlock()

	query = bindSQLPlaceholders(query, bindArgs)
	rows, err := querySQL(db, query)
	if err != nil {
		return nil, err
	}
	var res []map[string]interface{}
	for _, r := range rows {
		if rm, ok := r.(map[string]interface{}); ok {
			res = append(res, rm)
		}
	}
	return res, nil
}

// CloseSQL menutup handle basis data dan menyimpannya ke disk.
func CloseSQL(handle int64) (bool, error) {
	sqlDBMu.Lock()
	db, exists := sqlDBRegistry[handle]
	delete(sqlDBRegistry, handle)
	sqlDBMu.Unlock()

	if !exists {
		return false, nil
	}

	db.mu.Lock()
	if db.FilePath != ":memori:" && db.FilePath != "" {
		saveSQLToDisk(db)
	}
	db.mu.Unlock()

	return true, nil
}

func initSQL() {
	m := &Module{
		Name:    "sql",
		Members: make(map[string]interface{}),
	}

	// sql.buka(nama_berkas) -> Handle (Bilangan)
	m.Members["buka"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return int64(0), fmt.Errorf("sql.buka mengharapkan nama berkas basis data (misal ':memori:' atau 'data.db')")
		}
		path := fmt.Sprint(args[0])
		return OpenSQL(path)
	})

	// sql.eksekusi(handle, kueri_sql, ...argumen) -> Bilangan (jumlah baris terpengaruh)
	m.Members["eksekusi"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return int64(0), fmt.Errorf("sql.eksekusi membutuhkan minimal 2 argumen: handle dan string SQL")
		}
		id := toInt(args[0])
		query := fmt.Sprint(args[1])
		var bindArgs []interface{}
		if len(args) > 2 {
			bindArgs = args[2:]
		}
		return ExecuteSQL(id, query, bindArgs...)
	})

	// sql.kueri(handle, kueri_sql, ...argumen) -> Daftar (array of maps)
	m.Members["kueri"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return []interface{}{}, fmt.Errorf("sql.kueri membutuhkan minimal 2 argumen: handle dan string SQL")
		}
		id := toInt(args[0])
		sqlDBMu.Lock()
		db, exists := sqlDBRegistry[id]
		sqlDBMu.Unlock()
		if !exists {
			return []interface{}{}, fmt.Errorf("koneksi basis data SQL dengan handle %d tidak ditemukan", id)
		}

		query := fmt.Sprint(args[1])
		var bindArgs []interface{}
		if len(args) > 2 {
			bindArgs = args[2:]
		}

		db.mu.Lock()
		defer db.mu.Unlock()

		query = bindSQLPlaceholders(query, bindArgs)
		return querySQL(db, query)
	})

	// sql.tabel_daftar(handle) -> Daftar nama tabel
	m.Members["tabel_daftar"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return []interface{}{}, fmt.Errorf("sql.tabel_daftar membutuhkan handle")
		}
		id := toInt(args[0])
		sqlDBMu.Lock()
		db, exists := sqlDBRegistry[id]
		sqlDBMu.Unlock()
		if !exists {
			return []interface{}{}, fmt.Errorf("handle %d tidak valid", id)
		}

		db.mu.Lock()
		defer db.mu.Unlock()

		var names []interface{}
		for tName := range db.Tables {
			names = append(names, tName)
		}
		return names, nil
	})

	// sql.tutup(handle) -> Logika
	m.Members["tutup"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return false, fmt.Errorf("sql.tutup membutuhkan handle")
		}
		id := toInt(args[0])
		return CloseSQL(id)
	})

	registerModule(m)
}

func bindSQLPlaceholders(sql string, args []interface{}) string {
	for _, arg := range args {
		valStr := ""
		switch v := arg.(type) {
		case string:
			valStr = "'" + strings.ReplaceAll(v, "'", "''") + "'"
		case int64, int, float64:
			valStr = fmt.Sprint(v)
		case bool:
			if v {
				valStr = "1"
			} else {
				valStr = "0"
			}
		default:
			valStr = "'" + fmt.Sprint(v) + "'"
		}
		idx := strings.Index(sql, "?")
		if idx == -1 {
			break
		}
		sql = sql[:idx] + valStr + sql[idx+1:]
	}
	return sql
}

func executeSQLCommand(db *SQLDatabase, rawQuery string) (int64, error) {
	q := strings.TrimSpace(rawQuery)
	upper := strings.ToUpper(q)

	if strings.HasPrefix(upper, "CREATE TABLE") {
		// CREATE TABLE [IF NOT EXISTS] nama (col1, col2, ...)
		parts := strings.SplitN(q, "(", 2)
		if len(parts) < 2 {
			return 0, fmt.Errorf("sintaks CREATE TABLE tidak valid")
		}
		header := strings.TrimSpace(parts[0])
		colDefs := strings.TrimSuffix(strings.TrimSpace(parts[1]), ")")

		headerUpper := strings.ToUpper(header)
		tableName := ""
		if strings.Contains(headerUpper, "IF NOT EXISTS") {
			tableName = strings.TrimSpace(header[strings.Index(headerUpper, "IF NOT EXISTS")+13:])
		} else {
			headerTokens := strings.Fields(header)
			if len(headerTokens) >= 3 {
				tableName = headerTokens[2]
			}
		}

		if tableName == "" {
			return 0, fmt.Errorf("nama tabel tidak ditemukan dalam CREATE TABLE")
		}

		if _, exists := db.Tables[tableName]; exists && strings.Contains(headerUpper, "IF NOT EXISTS") {
			return 0, nil
		}

		var cols []string
		for _, colDef := range strings.Split(colDefs, ",") {
			cTokens := strings.Fields(strings.TrimSpace(colDef))
			if len(cTokens) > 0 {
				cols = append(cols, cTokens[0])
			}
		}

		db.Tables[tableName] = &SQLTable{
			Name:    tableName,
			Columns: cols,
			Rows:    []map[string]interface{}{},
		}
		return 1, nil
	}

	if strings.HasPrefix(upper, "INSERT INTO") {
		// INSERT INTO nama (c1, c2) VALUES (v1, v2)
		parts := strings.Split(q, "VALUES")
		if len(parts) < 2 {
			parts = strings.Split(q, "values")
		}
		if len(parts) < 2 {
			return 0, fmt.Errorf("sintaks INSERT INTO tidak valid, VALUES tidak ditemukan")
		}

		left := strings.TrimSpace(parts[0])
		valsPart := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(parts[1]), "("), ")")

		tableAndCols := strings.TrimPrefix(left, "INSERT INTO")
		tableAndCols = strings.TrimPrefix(tableAndCols, "insert into")
		tableAndCols = strings.TrimSpace(tableAndCols)

		tableName := tableAndCols
		var explicitCols []string
		if strings.Contains(tableAndCols, "(") {
			subParts := strings.SplitN(tableAndCols, "(", 2)
			tableName = strings.TrimSpace(subParts[0])
			cStr := strings.TrimSuffix(strings.TrimSpace(subParts[1]), ")")
			for _, c := range strings.Split(cStr, ",") {
				explicitCols = append(explicitCols, strings.TrimSpace(c))
			}
		}

		tbl, exists := db.Tables[tableName]
		if !exists {
			return 0, fmt.Errorf("tabel '%s' tidak ditemukan", tableName)
		}

		var rawVals []string
		for _, val := range strings.Split(valsPart, ",") {
			rawVals = append(rawVals, parseSQLValue(val))
		}

		targetCols := explicitCols
		if len(targetCols) == 0 {
			targetCols = tbl.Columns
		}

		row := make(map[string]interface{})
		for i, col := range targetCols {
			if i < len(rawVals) {
				row[col] = rawVals[i]
			} else {
				row[col] = nil
			}
		}

		tbl.Rows = append(tbl.Rows, row)
		return 1, nil
	}

	if strings.HasPrefix(upper, "UPDATE ") {
		setIdx := strings.Index(upper, " SET ")
		if setIdx == -1 {
			return 0, fmt.Errorf("sintaks UPDATE tidak valid")
		}
		tableName := strings.TrimSpace(q[7:setIdx])
		tbl, exists := db.Tables[tableName]
		if !exists {
			return 0, fmt.Errorf("tabel '%s' tidak ditemukan", tableName)
		}

		afterSet := q[setIdx+5:]
		upperAfterSet := upper[setIdx+5:]
		whereIdx := strings.Index(upperAfterSet, " WHERE ")
		setPart := afterSet
		whereClause := ""
		if whereIdx != -1 {
			setPart = afterSet[:whereIdx]
			whereClause = strings.TrimSpace(afterSet[whereIdx+7:])
		}

		updates := make(map[string]string)
		for _, assign := range strings.Split(setPart, ",") {
			kv := strings.SplitN(assign, "=", 2)
			if len(kv) == 2 {
				updates[strings.TrimSpace(kv[0])] = parseSQLValue(kv[1])
			}
		}

		updated := int64(0)
		for _, row := range tbl.Rows {
			if whereClause == "" || evalSQLCondition(row, whereClause) {
				for k, v := range updates {
					row[k] = v
				}
				updated++
			}
		}
		return updated, nil
	}

	if strings.HasPrefix(upper, "DROP TABLE") {
		tokens := strings.Fields(q)
		if len(tokens) < 3 {
			return 0, fmt.Errorf("sintaks DROP TABLE tidak valid")
		}
		tableName := tokens[len(tokens)-1]
		delete(db.Tables, tableName)
		return 1, nil
	}

	if strings.HasPrefix(upper, "DELETE FROM") {
		tokens := strings.Fields(q)
		if len(tokens) < 3 {
			return 0, fmt.Errorf("sintaks DELETE FROM tidak valid")
		}
		tableName := tokens[2]
		tbl, exists := db.Tables[tableName]
		if !exists {
			return 0, fmt.Errorf("tabel '%s' tidak ditemukan", tableName)
		}

		whereIdx := strings.Index(upper, "WHERE")
		if whereIdx == -1 {
			count := int64(len(tbl.Rows))
			tbl.Rows = []map[string]interface{}{}
			return count, nil
		}

		whereClause := strings.TrimSpace(q[whereIdx+5:])
		var newRows []map[string]interface{}
		deleted := int64(0)
		for _, row := range tbl.Rows {
			if evalSQLCondition(row, whereClause) {
				deleted++
			} else {
				newRows = append(newRows, row)
			}
		}
		tbl.Rows = newRows
		return deleted, nil
	}

	return 0, fmt.Errorf("perintah SQL tidak dikenali: %s", rawQuery)
}

func querySQL(db *SQLDatabase, rawQuery string) ([]interface{}, error) {
	q := strings.TrimSpace(rawQuery)
	upper := strings.ToUpper(q)

	if !strings.HasPrefix(upper, "SELECT") {
		return nil, fmt.Errorf("kueri SQL harus diawali dengan SELECT")
	}

	fromIdx := strings.Index(upper, "FROM")
	if fromIdx == -1 {
		return nil, fmt.Errorf("klausa FROM tidak ditemukan dalam kueri SELECT")
	}

	colsPart := strings.TrimSpace(q[6:fromIdx])
	afterFrom := strings.TrimSpace(q[fromIdx+4:])

	// Parsing WHERE, ORDER BY, LIMIT
	whereClause := ""
	orderCol := ""
	orderDesc := false
	limitCount := -1

	upperAfterFrom := strings.ToUpper(afterFrom)
	whereIdx := strings.Index(upperAfterFrom, "WHERE")
	orderIdx := strings.Index(upperAfterFrom, "ORDER BY")
	limitIdx := strings.Index(upperAfterFrom, "LIMIT")

	tableNameEnd := len(afterFrom)
	for _, idx := range []int{whereIdx, orderIdx, limitIdx} {
		if idx != -1 && idx < tableNameEnd {
			tableNameEnd = idx
		}
	}
	tableName := strings.TrimSpace(afterFrom[:tableNameEnd])

	tbl, exists := db.Tables[tableName]
	if !exists {
		return nil, fmt.Errorf("tabel '%s' tidak ditemukan", tableName)
	}

	if whereIdx != -1 {
		endWhere := len(afterFrom)
		for _, idx := range []int{orderIdx, limitIdx} {
			if idx != -1 && idx > whereIdx && idx < endWhere {
				endWhere = idx
			}
		}
		whereClause = strings.TrimSpace(afterFrom[whereIdx+5 : endWhere])
	}

	if orderIdx != -1 {
		endOrder := len(afterFrom)
		if limitIdx != -1 && limitIdx > orderIdx {
			endOrder = limitIdx
		}
		orderPart := strings.TrimSpace(afterFrom[orderIdx+8 : endOrder])
		oTokens := strings.Fields(orderPart)
		if len(oTokens) > 0 {
			orderCol = oTokens[0]
			if len(oTokens) > 1 && strings.ToUpper(oTokens[1]) == "DESC" {
				orderDesc = true
			}
		}
	}

	if limitIdx != -1 {
		limitStr := strings.TrimSpace(afterFrom[limitIdx+5:])
		limitCount, _ = strconv.Atoi(limitStr)
	}

	// Filter baris
	var matchedRows []map[string]interface{}
	for _, row := range tbl.Rows {
		if whereClause == "" || evalSQLCondition(row, whereClause) {
			matchedRows = append(matchedRows, row)
		}
	}

	// Urutkan baris jika ORDER BY ada
	if orderCol != "" {
		sort.Slice(matchedRows, func(i, j int) bool {
			v1 := fmt.Sprint(matchedRows[i][orderCol])
			v2 := fmt.Sprint(matchedRows[j][orderCol])
			if orderDesc {
				return v1 > v2
			}
			return v1 < v2
		})
	}

	// Potong baris jika LIMIT ada
	if limitCount > 0 && limitCount < len(matchedRows) {
		matchedRows = matchedRows[:limitCount]
	}

	// Projeksi kolom
	var results []interface{}
	isSelectAll := colsPart == "*"
	var selectedCols []string
	if !isSelectAll {
		for _, c := range strings.Split(colsPart, ",") {
			selectedCols = append(selectedCols, strings.TrimSpace(c))
		}
	}

	for _, r := range matchedRows {
		if isSelectAll {
			results = append(results, r)
		} else {
			projected := make(map[string]interface{})
			for _, sc := range selectedCols {
				projected[sc] = r[sc]
			}
			results = append(results, projected)
		}
	}

	return results, nil
}

func parseSQLValue(raw string) string {
	s := strings.TrimSpace(raw)
	if (strings.HasPrefix(s, "'") && strings.HasSuffix(s, "'")) ||
		(strings.HasPrefix(s, "\"") && strings.HasSuffix(s, "\"")) {
		return s[1 : len(s)-1]
	}
	return s
}

func evalSingleSQLCondition(row map[string]interface{}, cond string) bool {
	cond = strings.TrimSpace(cond)
	for _, op := range []string{"!=", ">=", "<=", "=", ">", "<"} {
		if strings.Contains(cond, op) {
			parts := strings.SplitN(cond, op, 2)
			col := strings.TrimSpace(parts[0])
			targetVal := parseSQLValue(parts[1])
			actualVal := fmt.Sprint(row[col])

			aNum, aErr := strconv.ParseFloat(actualVal, 64)
			tNum, tErr := strconv.ParseFloat(targetVal, 64)
			bothNum := aErr == nil && tErr == nil

			switch op {
			case "=":
				if bothNum {
					return aNum == tNum
				}
				return actualVal == targetVal
			case "!=":
				if bothNum {
					return aNum != tNum
				}
				return actualVal != targetVal
			case ">=":
				if bothNum {
					return aNum >= tNum
				}
				return actualVal >= targetVal
			case "<=":
				if bothNum {
					return aNum <= tNum
				}
				return actualVal <= targetVal
			case ">":
				if bothNum {
					return aNum > tNum
				}
				return actualVal > targetVal
			case "<":
				if bothNum {
					return aNum < tNum
				}
				return actualVal < targetVal
			}
		}
	}
	return true
}

func evalSQLCondition(row map[string]interface{}, cond string) bool {
	cond = strings.TrimSpace(cond)
	if cond == "" {
		return true
	}
	// Pecah kondisi AND secara case-insensitive sederhana
	upper := strings.ToUpper(cond)
	start := 0
	for {
		idx := strings.Index(upper[start:], " AND ")
		if idx == -1 {
			return evalSingleSQLCondition(row, cond[start:])
		}
		if !evalSingleSQLCondition(row, cond[start:start+idx]) {
			return false
		}
		start += idx + 5
	}
}

func saveSQLToDisk(db *SQLDatabase) {
	data, err := json.MarshalIndent(db.Tables, "", "  ")
	if err == nil {
		_ = os.WriteFile(db.FilePath, data, 0644)
	}
}

