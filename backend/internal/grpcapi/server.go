package grpcapi

import (
	"context"
	"errors"
	"strings"
	"time"

	keptangv1 "github.com/Muegoo/keptang/backend/gen/keptang/v1"
	"github.com/Muegoo/keptang/backend/internal/auth"
	"github.com/Muegoo/keptang/backend/internal/money"
	"github.com/Muegoo/keptang/backend/internal/store"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

type Deps struct {
	Store        *store.Store
	Authenticate Authenticator
}

// NewServer สร้าง grpc.Server พร้อม Unary/Stream Auth Interceptors และ gRPC Reflection (ใช้กับ grpcurl/Postman ได้ทันที)
func NewServer(deps Deps) *grpc.Server {
	srv := grpc.NewServer(
		grpc.UnaryInterceptor(UnaryAuthInterceptor(deps.Authenticate)),
		grpc.StreamInterceptor(StreamAuthInterceptor(deps.Authenticate)),
	)
	keptangv1.RegisterLedgerServiceServer(srv, &LedgerServer{store: deps.Store})
	reflection.Register(srv)
	return srv
}

type LedgerServer struct {
	keptangv1.UnimplementedLedgerServiceServer
	store *store.Store
}

func currentUser(ctx context.Context) (store.User, error) {
	u, ok := auth.UserFrom(ctx)
	if !ok {
		return store.User{}, status.Error(codes.Unauthenticated, "ไม่พบผู้ใช้ใน context")
	}
	return u, nil
}

func (s *LedgerServer) GetMe(ctx context.Context, _ *keptangv1.GetMeRequest) (*keptangv1.GetMeResponse, error) {
	u, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	return &keptangv1.GetMeResponse{
		Id:          u.ID.String(),
		DisplayName: u.DisplayName,
		Timezone:    u.Timezone,
	}, nil
}

func (s *LedgerServer) ListAccounts(ctx context.Context, _ *keptangv1.ListAccountsRequest) (*keptangv1.ListAccountsResponse, error) {
	u, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.store.ListAccounts(ctx, u.ID)
	if err != nil {
		return nil, status.Error(codes.Internal, "อ่านบัญชีไม่สำเร็จ")
	}
	out := make([]*keptangv1.Account, 0, len(list))
	for _, a := range list {
		out = append(out, accountToProto(a))
	}
	return &keptangv1.ListAccountsResponse{Accounts: out}, nil
}

func (s *LedgerServer) CreateAccount(ctx context.Context, req *keptangv1.CreateAccountRequest) (*keptangv1.Account, error) {
	u, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.GetName())
	if name == "" || len([]rune(name)) > 80 {
		return nil, status.Error(codes.InvalidArgument, "name ต้องมีความยาว 1 ถึง 80 ตัวอักษร")
	}
	if req.GetBalanceSatang() < 0 || req.GetBalanceSatang() > store.MaxSafeSatang {
		return nil, status.Error(codes.InvalidArgument, "balance_satang ต้องไม่ติดลบและไม่เกินขอบเขต")
	}
	created, err := s.store.CreateAccount(ctx, u.ID, store.Account{
		Name:    name,
		Kind:    req.GetKind(),
		Balance: money.Satang(req.GetBalanceSatang()),
	})
	if err != nil {
		return nil, mapStoreError(err)
	}
	return accountToProto(created), nil
}

func (s *LedgerServer) ListPockets(ctx context.Context, _ *keptangv1.ListPocketsRequest) (*keptangv1.ListPocketsResponse, error) {
	u, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.store.ListPockets(ctx, u.ID)
	if err != nil {
		return nil, status.Error(codes.Internal, "อ่านเป้าหมายไม่สำเร็จ")
	}
	out := make([]*keptangv1.Pocket, 0, len(list))
	for _, p := range list {
		out = append(out, pocketToProto(p))
	}
	return &keptangv1.ListPocketsResponse{Pockets: out}, nil
}

func (s *LedgerServer) CreatePocket(ctx context.Context, req *keptangv1.CreatePocketRequest) (*keptangv1.Pocket, error) {
	u, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	created, err := s.store.CreatePocket(ctx, u.ID, store.Pocket{
		Name:   req.GetName(),
		Icon:   req.GetIcon(),
		Color:  req.GetColor(),
		Saved:  money.Satang(req.GetSavedSatang()),
		Target: money.Satang(req.GetTargetSatang()),
	})
	if err != nil {
		return nil, mapStoreError(err)
	}
	return pocketToProto(created), nil
}

func (s *LedgerServer) DeletePocket(ctx context.Context, req *keptangv1.DeletePocketRequest) (*keptangv1.DeletePocketResponse, error) {
	u, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "id ไม่ถูกรูปแบบ")
	}
	if err := s.store.DeletePocket(ctx, u.ID, id); err != nil {
		return nil, mapStoreError(err)
	}
	return &keptangv1.DeletePocketResponse{}, nil
}

func (s *LedgerServer) CreateTransaction(ctx context.Context, req *keptangv1.CreateTransactionRequest) (*keptangv1.Transaction, error) {
	u, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	dir, ok := protoToDirection(req.GetDirection())
	if !ok {
		return nil, status.Error(codes.InvalidArgument, "direction ต้องเป็น INCOME, EXPENSE หรือ TRANSFER")
	}
	if req.GetAmountSatang() <= 0 || req.GetAmountSatang() > store.MaxSafeSatang {
		return nil, status.Error(codes.InvalidArgument, "amount_satang ต้องมากกว่า 0 และไม่เกินขอบเขต")
	}
	occurredAt, err := time.Parse(time.RFC3339, req.GetOccurredAt())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "occurred_at ต้องเป็น RFC3339")
	}
	categoryID, err := parseOptionalUUID(req.GetCategoryId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "category_id ไม่ถูกรูปแบบ")
	}
	accountID, err := parseOptionalUUID(req.GetAccountId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "account_id ไม่ถูกรูปแบบ")
	}
	toAccountID, err := parseOptionalUUID(req.GetToAccountId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "to_account_id ไม่ถูกรูปแบบ")
	}

	created, err := s.store.CreateTransaction(ctx, u.ID, store.NewTransaction{
		OccurredAt:       occurredAt,
		AmountSatang:     money.Satang(req.GetAmountSatang()),
		Direction:        dir,
		CategoryID:       categoryID,
		CounterpartyName: strings.TrimSpace(req.GetCounterpartyName()),
		Note:             strings.TrimSpace(req.GetNote()),
		AccountID:        accountID,
		ToAccountID:      toAccountID,
		Source:           "manual",
	})
	if err != nil {
		return nil, mapStoreError(err)
	}
	return transactionToProto(created), nil
}

// StreamTransactions เป็น Server Streaming RPC ที่ทยอยส่งรายการทีละแถวกลับไปยัง client
func (s *LedgerServer) StreamTransactions(req *keptangv1.StreamTransactionsRequest, stream keptangv1.LedgerService_StreamTransactionsServer) error {
	ctx := stream.Context()
	u, err := currentUser(ctx)
	if err != nil {
		return err
	}
	var filter store.TransactionFilter
	if req.GetFrom() != "" {
		t, err := time.Parse(time.RFC3339, req.GetFrom())
		if err != nil {
			return status.Error(codes.InvalidArgument, "from ต้องเป็น RFC3339")
		}
		filter.From = t
	}
	if req.GetTo() != "" {
		t, err := time.Parse(time.RFC3339, req.GetTo())
		if err != nil {
			return status.Error(codes.InvalidArgument, "to ต้องเป็น RFC3339")
		}
		filter.To = t
	}
	if req.GetLimit() > 0 {
		filter.Limit = int(req.GetLimit())
	}

	rows, err := s.store.ListTransactions(ctx, u.ID, filter)
	if err != nil {
		return status.Error(codes.Internal, "อ่านรายการไม่สำเร็จ")
	}
	for _, row := range rows {
		if err := ctx.Err(); err != nil {
			return status.FromContextError(err).Err()
		}
		if err := stream.Send(transactionToProto(row)); err != nil {
			return err
		}
	}
	return nil
}

func mapStoreError(err error) error {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return status.Error(codes.NotFound, "ไม่พบข้อมูลที่ต้องการ")
	case errors.Is(err, store.ErrInsufficientFunds):
		return status.Error(codes.FailedPrecondition, "ยอดเงินในบัญชีไม่เพียงพอ")
	case errors.Is(err, store.ErrOverflow):
		return status.Error(codes.FailedPrecondition, "ยอดรวมเกินขอบเขตที่ระบบรองรับ")
	case errors.Is(err, store.ErrInvalidAccount), errors.Is(err, store.ErrCategoryNotFound), errors.Is(err, store.ErrCategoryKindMismatch):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, "ระบบขัดข้อง")
	}
}

func parseOptionalUUID(raw string) (*uuid.UUID, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func accountToProto(a store.Account) *keptangv1.Account {
	return &keptangv1.Account{
		Id:            a.ID.String(),
		Name:          a.Name,
		Kind:          a.Kind,
		BalanceSatang: int64(a.Balance),
	}
}

func pocketToProto(p store.Pocket) *keptangv1.Pocket {
	return &keptangv1.Pocket{
		Id:           p.ID.String(),
		Name:         p.Name,
		Icon:         p.Icon,
		Color:        p.Color,
		SavedSatang:  int64(p.Saved),
		TargetSatang: int64(p.Target),
	}
}

func protoToDirection(d keptangv1.Direction) (string, bool) {
	switch d {
	case keptangv1.Direction_DIRECTION_INCOME:
		return "income", true
	case keptangv1.Direction_DIRECTION_EXPENSE:
		return "expense", true
	case keptangv1.Direction_DIRECTION_TRANSFER:
		return "transfer", true
	default:
		return "", false
	}
}

func directionToProto(d string) keptangv1.Direction {
	switch d {
	case "income":
		return keptangv1.Direction_DIRECTION_INCOME
	case "expense":
		return keptangv1.Direction_DIRECTION_EXPENSE
	case "transfer":
		return keptangv1.Direction_DIRECTION_TRANSFER
	default:
		return keptangv1.Direction_DIRECTION_UNSPECIFIED
	}
}

func transactionToProto(t store.Transaction) *keptangv1.Transaction {
	out := &keptangv1.Transaction{
		Id:               t.ID.String(),
		OccurredAt:       t.OccurredAt.UTC().Format(time.RFC3339),
		AmountSatang:     int64(t.AmountSatang),
		Direction:        directionToProto(t.Direction),
		CounterpartyName: t.CounterpartyName,
		Note:             t.Note,
		Source:           t.Source,
	}
	if t.CategoryID != nil {
		out.CategoryId = t.CategoryID.String()
	}
	if t.AccountID != nil {
		out.AccountId = t.AccountID.String()
	}
	if t.ToAccountID != nil {
		out.ToAccountId = t.ToAccountID.String()
	}
	return out
}
