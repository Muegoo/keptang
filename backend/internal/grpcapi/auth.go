// Package grpcapi ให้บริการ Keptang ผ่าน Pure gRPC (HTTP/2 + Protobuf)
// ไม่มี SQL ใน package นี้ — เรียกใช้ internal/store และ internal/auth เดิมทั้งหมด
package grpcapi

import (
	"context"
	"log"
	"strings"

	"github.com/Muegoo/keptang/backend/internal/auth"
	"github.com/Muegoo/keptang/backend/internal/store"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// Authenticator ตรวจสิทธิ์จาก gRPC incoming context และคืนผู้ใช้ที่ยืนยันตัวตนแล้ว
type Authenticator func(ctx context.Context) (store.User, error)

// LineAuthenticator ตรวจ LINE ES256 ID Token จาก gRPC metadata ("authorization: Bearer <token>")
// แล้วหา/สร้างผู้ใช้พร้อมหมวดหมู่ตั้งต้นใน store (logic เดียวกับ HTTP auth middleware)
func LineAuthenticator(verifier *auth.Verifier, users auth.UserEnsurer) Authenticator {
	return func(ctx context.Context) (store.User, error) {
		token, ok := bearerFromMetadata(ctx)
		if !ok {
			return store.User{}, status.Error(codes.Unauthenticated, "ต้องส่ง LIFF ID token มาใน metadata authorization")
		}
		identity, err := verifier.Verify(ctx, token)
		if err != nil {
			log.Printf("gRPC ปฏิเสธ token: %v", err)
			return store.User{}, status.Error(codes.Unauthenticated, "ID token ใช้ไม่ได้")
		}
		user, err := users.EnsureUserWithDefaults(ctx, identity.LineUserID, identity.DisplayName)
		if err != nil {
			log.Printf("gRPC หาหรือสร้างผู้ใช้ไม่สำเร็จ: %v", err)
			return store.User{}, status.Error(codes.Internal, "ระบบขัดข้อง")
		}
		return user, nil
	}
}

func bearerFromMetadata(ctx context.Context) (string, bool) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", false
	}
	for _, raw := range md.Get("authorization") {
		if token, found := strings.CutPrefix(raw, "Bearer "); found {
			token = strings.TrimSpace(token)
			if token != "" {
				return token, true
			}
		}
	}
	return "", false
}

// UnaryAuthInterceptor ห่อทุก Unary RPC — fail-closed เมื่อ authenticate == nil
func UnaryAuthInterceptor(authenticate Authenticator) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if authenticate == nil {
			return nil, status.Error(codes.Unauthenticated, "ต้องยืนยันตัวตนก่อนใช้งาน")
		}
		user, err := authenticate(ctx)
		if err != nil {
			return nil, err
		}
		return handler(auth.WithUser(ctx, user), req)
	}
}

type wrappedServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedServerStream) Context() context.Context { return w.ctx }

// StreamAuthInterceptor ห่อทุก Streaming RPC (เช่น StreamTransactions) — fail-closed เช่นกัน
func StreamAuthInterceptor(authenticate Authenticator) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, _ *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		if authenticate == nil {
			return status.Error(codes.Unauthenticated, "ต้องยืนยันตัวตนก่อนใช้งาน")
		}
		user, err := authenticate(ss.Context())
		if err != nil {
			return err
		}
		return handler(srv, &wrappedServerStream{
			ServerStream: ss,
			ctx:          auth.WithUser(ss.Context(), user),
		})
	}
}
