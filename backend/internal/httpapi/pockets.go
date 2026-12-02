package httpapi

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/Muegoo/keptang/backend/internal/money"
	"github.com/Muegoo/keptang/backend/internal/slippreview"
	"github.com/Muegoo/keptang/backend/internal/store"
	"github.com/google/uuid"
)

func pocketJSON(p store.Pocket) map[string]string {
	return map[string]string{
		"id":     p.ID.String(),
		"name":   p.Name,
		"icon":   p.Icon,
		"color":  p.Color,
		"saved":  p.Saved.String(),
		"target": p.Target.String(),
	}
}

func pocketInput(w http.ResponseWriter, r *http.Request) (store.Pocket, string) {
	var body struct {
		Name   string `json:"name"`
		Icon   string `json:"icon"`
		Color  string `json:"color"`
		Saved  string `json:"saved"`
		Target string `json:"target"`
	}
	if decodeJSONBody(w, r, &body, singleJSONLimit) != nil {
		return store.Pocket{}, "อ่าน JSON ไม่ได้"
	}
	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" || len([]rune(body.Name)) > 80 {
		return store.Pocket{}, "name ต้องมีความยาว 1 ถึง 80 ตัวอักษร"
	}
	saved, err := money.ParseBaht(body.Saved)
	if err != nil || int64(saved) > store.MaxSafeSatang {
		return store.Pocket{}, "saved ต้องเป็นจำนวนไม่ติดลบและไม่เกินขอบเขต"
	}
	target, err := money.ParseBaht(body.Target)
	if err != nil || target <= 0 || int64(target) > store.MaxSafeSatang {
		return store.Pocket{}, "target ต้องมากกว่า 0 และไม่เกินขอบเขต"
	}
	return store.Pocket{
		Name:   body.Name,
		Icon:   body.Icon,
		Color:  body.Color,
		Saved:  saved,
		Target: target,
	}, ""
}

func handleListPockets(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := resourceUser(w, r)
		if !ok {
			return
		}
		list, err := st.ListPockets(r.Context(), u.ID)
		if err != nil {
			log.Printf("อ่าน pockets ไม่สำเร็จ: %v", err)
			writeError(w, http.StatusInternalServerError, "ระบบขัดข้อง")
			return
		}
		out := make([]map[string]string, 0, len(list))
		for _, p := range list {
			out = append(out, pocketJSON(p))
		}
		writeJSON(w, http.StatusOK, map[string]any{"pockets": out})
	}
}

func handleCreatePocket(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := resourceUser(w, r)
		if !ok {
			return
		}
		in, msg := pocketInput(w, r)
		if msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
		p, err := st.CreatePocket(r.Context(), u.ID, in)
		if err != nil {
			log.Printf("สร้าง pocket ไม่สำเร็จ: %v", err)
			writeError(w, http.StatusInternalServerError, "ระบบขัดข้อง")
			return
		}
		writeJSON(w, http.StatusCreated, pocketJSON(p))
	}
}

func handleUpdatePocket(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := resourceUser(w, r)
		if !ok {
			return
		}
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "id ไม่ถูกรูปแบบ")
			return
		}
		in, msg := pocketInput(w, r)
		if msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
		p, err := st.UpdatePocket(r.Context(), u.ID, id, in)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "ไม่พบเป้าหมายนี้")
			return
		}
		if err != nil {
			log.Printf("แก้ pocket ไม่สำเร็จ: %v", err)
			writeError(w, http.StatusInternalServerError, "ระบบขัดข้อง")
			return
		}
		writeJSON(w, http.StatusOK, pocketJSON(p))
	}
}

func handleDeletePocket(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := resourceUser(w, r)
		if !ok {
			return
		}
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "id ไม่ถูกรูปแบบ")
			return
		}
		err = st.DeletePocket(r.Context(), u.ID, id)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "ไม่พบเป้าหมายนี้")
			return
		}
		if err != nil {
			log.Printf("ลบ pocket ไม่สำเร็จ: %v", err)
			writeError(w, http.StatusInternalServerError, "ระบบขัดข้อง")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleSlipEngines(ocrReader, aiReader slippreview.Reader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := resourceUser(w, r); !ok {
			return
		}
		hasOCR := ocrReader != nil
		hasAI := aiReader != nil
		def := ""
		if hasOCR {
			def = "ocr"
		} else if hasAI {
			def = "ai"
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ocr":     hasOCR,
			"ai":      hasAI,
			"default": def,
		})
	}
}

func handleReadSlip(ocrReader, aiReader slippreview.Reader) http.HandlerFunc {
	var ocrSrv, aiSrv *slippreview.Server
	if ocrReader != nil {
		ocrSrv = slippreview.New(ocrReader)
	}
	if aiReader != nil {
		aiSrv = slippreview.New(aiReader)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := resourceUser(w, r); !ok {
			return
		}
		engine := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("engine")))
		if engine == "" {
			if ocrSrv != nil {
				engine = "ocr"
			} else if aiSrv != nil {
				engine = "ai"
			} else {
				writeError(w, http.StatusServiceUnavailable, "ระบบอ่านสลิปยังไม่ได้เปิดใช้งาน")
				return
			}
		}
		switch engine {
		case "ocr":
			if ocrSrv == nil {
				writeError(w, http.StatusServiceUnavailable, "ระบบอ่านสลิปด้วย OCR ยังไม่ได้เปิดใช้งาน")
				return
			}
			ocrSrv.HandleRead(w, r)
		case "ai":
			if aiSrv == nil {
				writeError(w, http.StatusServiceUnavailable, "ระบบอ่านสลิปด้วย AI ยังไม่ได้เปิดใช้งาน")
				return
			}
			aiSrv.HandleRead(w, r)
		default:
			writeError(w, http.StatusBadRequest, "engine ต้องเป็น ocr หรือ ai")
		}
	}
}
