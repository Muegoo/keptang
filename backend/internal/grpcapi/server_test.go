package grpcapi

import (
	"context"
	"io"
	"net"
	"os"
	"testing"
	"time"

	keptangv1 "github.com/Muegoo/keptang/backend/gen/keptang/v1"
	"github.com/Muegoo/keptang/backend/internal/store"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

func dialBufconn(t *testing.T, srv *grpc.Server) keptangv1.LedgerServiceClient {
	t.Helper()
	lis := bufconn.Listen(1 << 20)
	go func() {
		_ = srv.Serve(lis)
	}()
	t.Cleanup(func() {
		srv.GracefulStop()
		_ = lis.Close()
	})

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("dial bufconn: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return keptangv1.NewLedgerServiceClient(conn)
}

func TestGRPCRejectsUnauthenticatedRequest(t *testing.T) {
	srv := NewServer(Deps{Authenticate: nil}) // fail-closed
	client := dialBufconn(t, srv)

	_, err := client.GetMe(context.Background(), &keptangv1.GetMeRequest{})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("GetMe without auth got code=%v err=%v; want Unauthenticated", status.Code(err), err)
	}

	stream, err := client.StreamTransactions(context.Background(), &keptangv1.StreamTransactionsRequest{})
	if err != nil {
		t.Fatalf("open stream: %v", err)
	}
	_, err = stream.Recv()
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("StreamTransactions without auth got code=%v err=%v; want Unauthenticated", status.Code(err), err)
	}
}

func TestGRPCUnaryCRUDAndServerStreamingWithPostgres(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("ตั้ง TEST_DATABASE_URL เพื่อรัน gRPC integration test กับ PostgreSQL")
	}

	ctx := context.Background()
	st, err := store.OpenForTest(ctx, dbURL)
	if err != nil {
		t.Fatalf("OpenForTest: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	user, err := st.EnsureUserWithDefaults(ctx, "U-grpc-user", "มีนา gRPC")
	if err != nil {
		t.Fatalf("EnsureUserWithDefaults: %v", err)
	}

	srv := NewServer(Deps{
		Store: st,
		Authenticate: func(_ context.Context) (store.User, error) {
			return user, nil
		},
	})
	client := dialBufconn(t, srv)

	// 1. Unary: GetMe
	me, err := client.GetMe(ctx, &keptangv1.GetMeRequest{})
	if err != nil || me.GetDisplayName() != "มีนา gRPC" {
		t.Fatalf("GetMe = %+v, err=%v", me, err)
	}

	// 2. Unary: CreateAccount + ListAccounts
	acc, err := client.CreateAccount(ctx, &keptangv1.CreateAccountRequest{
		Name:          "บัญชีหลัก",
		Kind:          "bank",
		BalanceSatang: 100000, // 1,000.00 THB
	})
	if err != nil || acc.GetBalanceSatang() != 100000 {
		t.Fatalf("CreateAccount = %+v, err=%v", acc, err)
	}
	accList, err := client.ListAccounts(ctx, &keptangv1.ListAccountsRequest{})
	if err != nil || len(accList.GetAccounts()) != 1 {
		t.Fatalf("ListAccounts = %+v, err=%v", accList, err)
	}

	// 3. Unary: CreatePocket + ListPockets + DeletePocket
	pocket, err := client.CreatePocket(ctx, &keptangv1.CreatePocketRequest{
		Name:         "เงินสำรอง",
		Icon:         "shield",
		Color:        "blue",
		SavedSatang:  50000,
		TargetSatang: 500000,
	})
	if err != nil || pocket.GetId() == "" {
		t.Fatalf("CreatePocket = %+v, err=%v", pocket, err)
	}
	pockets, err := client.ListPockets(ctx, &keptangv1.ListPocketsRequest{})
	if err != nil || len(pockets.GetPockets()) != 1 {
		t.Fatalf("ListPockets = %+v, err=%v", pockets, err)
	}
	if _, err := client.DeletePocket(ctx, &keptangv1.DeletePocketRequest{Id: pocket.GetId()}); err != nil {
		t.Fatalf("DeletePocket: %v", err)
	}

	// 4. Unary: CreateTransaction + ตรวจ Insufficient Funds -> codes.FailedPrecondition
	now := time.Now().UTC().Format(time.RFC3339)
	_, err = client.CreateTransaction(ctx, &keptangv1.CreateTransactionRequest{
		OccurredAt:       now,
		AmountSatang:     25050,
		Direction:        keptangv1.Direction_DIRECTION_EXPENSE,
		CounterpartyName: "ร้านกาแฟ",
		AccountId:        acc.GetId(),
	})
	if err != nil {
		t.Fatalf("CreateTransaction expense: %v", err)
	}
	_, err = client.CreateTransaction(ctx, &keptangv1.CreateTransactionRequest{
		OccurredAt:       now,
		AmountSatang:     9999999, // เกินยอดคงเหลือในบัญชี
		Direction:        keptangv1.Direction_DIRECTION_EXPENSE,
		CounterpartyName: "ซื้อของเกินงบ",
		AccountId:        acc.GetId(),
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("overdraft CreateTransaction got code=%v err=%v; want FailedPrecondition", status.Code(err), err)
	}

	// 5. Server Streaming: StreamTransactions ทยอยรับทีละรายการจน io.EOF
	stream, err := client.StreamTransactions(ctx, &keptangv1.StreamTransactionsRequest{Limit: 10})
	if err != nil {
		t.Fatalf("StreamTransactions: %v", err)
	}
	var streamed []*keptangv1.Transaction
	for {
		tx, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("stream.Recv: %v", err)
		}
		streamed = append(streamed, tx)
	}
	if len(streamed) != 1 || streamed[0].GetAmountSatang() != 25050 || streamed[0].GetCounterpartyName() != "ร้านกาแฟ" {
		t.Fatalf("unexpected streamed transactions: %+v", streamed)
	}
}
