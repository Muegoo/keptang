package httpapi

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/Muegoo/keptang/backend/internal/auth"
	"github.com/Muegoo/keptang/backend/internal/export"
	"github.com/Muegoo/keptang/backend/internal/store"
	"github.com/google/uuid"
)

func handleExport(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UserFrom(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "ไม่พบผู้ใช้")
			return
		}

		format := r.URL.Query().Get("format")
		if format != "csv" && format != "xlsx" {
			writeError(w, http.StatusBadRequest, "format ต้องเป็น csv หรือ xlsx")
			return
		}

		filter, problem := parseTransactionFilter(r)
		if problem != "" {
			writeError(w, http.StatusBadRequest, problem)
			return
		}
		// export ควรได้ทุกรายการในช่วงที่เลือก ไม่ใช่แค่หน้าแรก
		filter.Limit = 1000

		rows, err := buildExportRows(r, st, user, filter)
		if err != nil {
			log.Printf("เตรียมข้อมูล export ไม่สำเร็จ: %v", err)
			writeError(w, http.StatusInternalServerError, "ระบบขัดข้อง")
			return
		}

		loc, err := time.LoadLocation(user.Timezone)
		if err != nil {
			loc = time.UTC
		}

		filename := fmt.Sprintf("keptang-%s.%s", time.Now().In(loc).Format("2006-01-02"), format)
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))

		if format == "csv" {
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			if err := export.WriteCSV(w, rows, loc); err != nil {
				// ส่งหัวไปแล้วจึงเปลี่ยน status ไม่ได้ ทำได้แค่บันทึกไว้
				log.Printf("เขียน CSV ระหว่างส่งไม่สำเร็จ: %v", err)
			}
			return
		}

		w.Header().Set("Content-Type",
			"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		if err := export.WriteXLSX(w, rows, loc); err != nil {
			log.Printf("เขียน Excel ระหว่างส่งไม่สำเร็จ: %v", err)
		}
	}
}

// buildExportRows ดึงรายการกับหมวดหมู่แล้วแทน category_id ด้วยชื่อที่คนอ่านเข้าใจ
func buildExportRows(r *http.Request, st *store.Store, user store.User, filter store.TransactionFilter) ([]export.Row, error) {
	transactions, err := st.ListTransactions(r.Context(), user.ID, filter)
	if err != nil {
		return nil, err
	}

	categories, err := st.ListCategories(r.Context(), user.ID)
	if err != nil {
		return nil, err
	}
	nameByID := make(map[uuid.UUID]string, len(categories))
	for _, c := range categories {
		nameByID[c.ID] = c.Name
	}

	rows := make([]export.Row, 0, len(transactions))
	for _, t := range transactions {
		categoryName := ""
		if t.CategoryID != nil {
			categoryName = nameByID[*t.CategoryID]
		}
		rows = append(rows, export.Row{
			OccurredAt:   t.OccurredAt,
			Direction:    t.Direction,
			Category:     categoryName,
			Counterparty: t.CounterpartyName,
			Note:         t.Note,
			AmountSatang: t.AmountSatang,
		})
	}
	return rows, nil
}
