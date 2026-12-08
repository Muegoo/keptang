package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/Muegoo/keptang/backend/internal/auth"
	"github.com/Muegoo/keptang/backend/internal/config"
	"github.com/Muegoo/keptang/backend/internal/grpcapi"
	"github.com/Muegoo/keptang/backend/internal/httpapi"
	"github.com/Muegoo/keptang/backend/internal/linewebhook"
	"github.com/Muegoo/keptang/backend/internal/slippreview"
	"github.com/Muegoo/keptang/backend/internal/store"
	"google.golang.org/grpc"

	// ฝังฐานข้อมูล timezone ไว้ในไบนารีเลย
	// image alpine ไม่มี tzdata ทำให้ time.LoadLocation("Asia/Bangkok") พัง
	// แล้วโค้ด export จะเงียบ ๆ ตกไปใช้ UTC ทำให้เวลาในไฟล์เพี้ยนไป 7 ชั่วโมง
	// โดยไม่มี error ให้ใครเห็น
	_ "time/tzdata"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("โหลดค่าตั้งค่าไม่สำเร็จ: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	st, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("เชื่อมฐานข้อมูลไม่สำเร็จ: %v", err)
	}
	defer st.Close()

	verifier := auth.NewVerifier(cfg.LineChannelID, auth.NewLineKeySource())

	var slipReader slippreview.Reader
	if cfg.PaddleOCRURL != "" {
		if err := slippreview.ValidateInternalPaddleURL(cfg.PaddleOCRURL); err != nil {
			log.Fatalf("PADDLE_OCR_URL ไม่ถูกต้อง: %v", err)
		}
		slipReader = slippreview.NewPaddleReader(cfg.PaddleOCRURL)
		log.Printf("เปิดใช้บริการอ่านสลิป OCR ผ่าน %s", cfg.PaddleOCRURL)
	}

	var slipAIReader slippreview.Reader
	if cfg.CFAccountID != "" && cfg.CFAPIToken != "" {
		slipAIReader = slippreview.NewWorkersAIReader(cfg.CFAccountID, cfg.CFAPIToken, cfg.CFAIModel)
		log.Printf("เปิดใช้บริการอ่านสลิป AI ผ่าน Cloudflare Workers AI")
	}

	var lineWebhookHandler http.Handler
	if cfg.LineChannelSecret != "" && cfg.LineChannelAccessToken != "" {
		webhookReader := slipAIReader
		if webhookReader == nil {
			webhookReader = slipReader
		}
		lineWebhookHandler = linewebhook.NewHandler(linewebhook.Config{
			ChannelSecret: cfg.LineChannelSecret,
			AccessToken:   cfg.LineChannelAccessToken,
			LiffID:        cfg.LiffID,
			Reader:        webhookReader,
		})
		log.Printf("เปิดรับ LINE Webhook ที่ POST /webhooks/line")
	}

	router := httpapi.NewRouter(httpapi.Deps{
		Store:        st,
		Auth:         auth.Middleware(verifier, st),
		SlipReader:   slipReader,
		SlipAIReader: slipAIReader,
		LineWebhook:  lineWebhookHandler,
		WebOrigin:    cfg.WebOrigin,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       20 * time.Second,
		WriteTimeout:      100 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 2)
	go func() {
		log.Printf("เริ่มให้บริการ HTTP ที่ %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	var grpcSrv *grpc.Server
	if cfg.GRPCPort != "" {
		lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
		if err != nil {
			log.Fatalf("เปิดพอร์ต gRPC :%s ไม่สำเร็จ: %v", cfg.GRPCPort, err)
		}
		grpcSrv = grpcapi.NewServer(grpcapi.Deps{
			Store:        st,
			Authenticate: grpcapi.LineAuthenticator(verifier, st),
		})
		go func() {
			log.Printf("เริ่มให้บริการ gRPC ที่ :%s", cfg.GRPCPort)
			if err := grpcSrv.Serve(lis); err != nil {
				errCh <- err
			}
		}()
	}

	select {
	case err := <-errCh:
		if err != nil {
			log.Fatalf("เซิร์ฟเวอร์หยุดทำงาน: %v", err)
		}
	case <-ctx.Done():
		log.Printf("ได้รับสัญญาณหยุดทำงาน กำลังปิดเซิร์ฟเวอร์อย่างปลอดภัย...")
		if grpcSrv != nil {
			grpcSrv.GracefulStop()
		}
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Fatalf("ปิดเซิร์ฟเวอร์ไม่สมบูรณ์: %v", err)
		}
	}
}
