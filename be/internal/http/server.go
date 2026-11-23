package httpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/netip"
	"time"

	httpSwagger "github.com/swaggo/http-swagger"

	"goskeleton/internal/model"
	"goskeleton/internal/service"
)

type HealthChecker interface {
	Check(ctx context.Context) service.Status
}

// NewHandler creates a new HTTP handler with all routes.
// @title GoSkeleton API
// @version 1.0
// @description This is a sample GoSkeleton API with finance, chat, and reporting features.
// @host localhost:8080
// @BasePath /
// @schemes http
func NewHandler(health HealthChecker, accounts AccountService, categories CategoryService, transactions TransactionService, imports ImportService, importMode service.ImportMode, budgets BudgetService, recurring RecurringService, reports ReportService, chat ChatService, attachments AttachmentService, jwtSecret string, allowedOrigins []string) http.Handler {
	mux := http.NewServeMux()

	// Health endpoint (local only)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if !isLocalRequest(r.RemoteAddr) {
			http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(health.Check(r.Context())); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	// Finance API endpoints (JWT protected)
	apiMux := http.NewServeMux()
	apiMux.HandleFunc("GET /api/accounts", handleListAccounts(accounts))
	apiMux.HandleFunc("POST /api/accounts", handleCreateAccount(accounts))
	apiMux.HandleFunc("PATCH /api/accounts/{id}", handleUpdateAccount(accounts))
	apiMux.HandleFunc("POST /api/accounts/{id}/adjustments", handleAdjustAccountBalance(accounts))
	apiMux.HandleFunc("DELETE /api/accounts/{id}", handleDeleteAccount(accounts, attachments))

	apiMux.HandleFunc("GET /api/categories", handleListCategories(categories))
	apiMux.HandleFunc("POST /api/categories", handleCreateCategory(categories))
	apiMux.HandleFunc("PATCH /api/categories/{id}", handleUpdateCategory(categories))
	apiMux.HandleFunc("DELETE /api/categories/{id}", handleDeleteCategory(categories))

	apiMux.HandleFunc("GET /api/transactions", handleListTransactions(transactions))
	apiMux.HandleFunc("GET /api/transactions/export.csv", handleExportTransactions(transactions))
	var importLimiter *rateLimiter
	if importMode != service.ImportModeStrict {
		importLimiter = newRateLimiter(20, time.Minute)
	}
	apiMux.HandleFunc("POST /api/transactions/import/preview", handlePreviewImportTransactions(imports, importLimiter))
	apiMux.HandleFunc("POST /api/transactions/import", handleImportTransactions(imports))
	apiMux.HandleFunc("POST /api/transactions", handleCreateTransaction(transactions))
	apiMux.HandleFunc("PATCH /api/transactions/{id}", handleUpdateTransaction(transactions))
	apiMux.HandleFunc("DELETE /api/transactions/{id}", handleDeleteTransaction(transactions, attachments))

	apiMux.HandleFunc("POST /api/transactions/{id}/attachments", handleUploadTransactionAttachment(attachments))
	apiMux.HandleFunc("GET /api/transactions/{id}/attachments", handleListTransactionAttachments(attachments))
	apiMux.HandleFunc("GET /api/attachments/{id}", handleDownloadAttachment(attachments))
	apiMux.HandleFunc("DELETE /api/attachments/{id}", handleDeleteAttachment(attachments))

	apiMux.HandleFunc("POST /api/transfers", handleCreateTransfer(transactions))
	apiMux.HandleFunc("DELETE /api/transfers/{group_id}", handleDeleteTransfer(transactions))

	apiMux.HandleFunc("GET /api/dashboard/summary", handleGetDashboardSummary(transactions))

	apiMux.HandleFunc("GET /api/budgets", HandleListBudgets(budgets))
	apiMux.HandleFunc("PUT /api/budgets", HandleUpsertBudget(budgets))
	apiMux.HandleFunc("DELETE /api/budgets/{category_id}", HandleDeleteBudget(budgets))

	apiMux.HandleFunc("GET /api/recurring", HandleListRecurring(recurring))
	apiMux.HandleFunc("POST /api/recurring", HandleCreateRecurring(recurring))
	apiMux.HandleFunc("PATCH /api/recurring/{id}", HandleUpdateRecurring(recurring))
	apiMux.HandleFunc("DELETE /api/recurring/{id}", HandleDeleteRecurring(recurring))
	apiMux.HandleFunc("POST /api/recurring/{id}/run-now", HandleRunRecurringNow(recurring))

	apiMux.HandleFunc("GET /api/reports/cashflow", HandleCashflowReport(reports))
	apiMux.HandleFunc("GET /api/reports/categories", HandleCategoryReport(reports))
	apiMux.HandleFunc("GET /api/reports/merchants", HandleMerchantReport(reports))

	chatLimiter := newRateLimiter(20, time.Minute)
	apiMux.HandleFunc("POST /api/chat", handleChat(chat, chatLimiter))
	apiMux.HandleFunc("POST /api/chat/files", handleChatFileUpload(chat, chatLimiter))
	apiMux.HandleFunc("GET /api/chat/history", handleChatHistory(chat))
	apiMux.HandleFunc("DELETE /api/chat/history", handleChatClear(chat))
	apiMux.HandleFunc("POST /api/chat/actions/{id}/confirm", handleChatConfirm(chat))
	apiMux.HandleFunc("POST /api/chat/actions/{id}/cancel", handleChatCancel(chat))

	mux.Handle("/api/", JWTAuth(jwtSecret)(apiMux))

	// Swagger UI
	mux.Handle("/swagger/", httpSwagger.WrapHandler)

	return CORS(allowedOrigins)(mux)
}

func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, model.ErrorResponse{Error: message})
}

func isLocalRequest(remoteAddr string) bool {
	addr, err := netip.ParseAddrPort(remoteAddr)
	if err != nil {
		return false
	}

	ip := addr.Addr()
	return ip.IsLoopback()
}
