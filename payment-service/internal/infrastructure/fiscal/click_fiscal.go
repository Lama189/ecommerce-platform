package fiscal

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/Lama189/ecommerce-platform/payment-service/internal/config"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/grpcclient"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/uow"
	"github.com/google/uuid"
)

type ClickFiscalClient struct {
	clickCfg   config.ClickConfig
	fiscalCfg  config.FiscalConfig
	uowManager uow.Manager
	httpClient *http.Client
	logger     *slog.Logger
}

func NewClickFiscalClient(
	clickCfg config.ClickConfig,
	fiscalCfg config.FiscalConfig,
	uowManager uow.Manager,
	logger *slog.Logger,
) *ClickFiscalClient {
	if logger == nil {
		logger = slog.Default()
	}
	return &ClickFiscalClient{
		clickCfg:   clickCfg,
		fiscalCfg:  fiscalCfg,
		uowManager: uowManager,
		httpClient: &http.Client{Timeout: 20 * time.Second},
		logger:     logger,
	}
}

func (c *ClickFiscalClient) SendReceiptAsync(ctx context.Context, txID uuid.UUID, order *grpcclient.OrderSnapshot) {
	if c.clickCfg.MerchantUserID == "" {
		c.logger.WarnContext(ctx, "click fiscal receipt skipped: CLICK_MERCHANT_USER_ID not configured", slog.String("tx_id", txID.String()))
		return
	}
	go func() {
		bgCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 25*time.Second)
		defer cancel()
		if err := c.SendReceipt(bgCtx, txID, order); err != nil {
			c.logger.ErrorContext(bgCtx, "click fiscal receipt failed", slog.String("tx_id", txID.String()), slog.Any("error", err))
		}
	}()
}

func (c *ClickFiscalClient) SendReceipt(ctx context.Context, txID uuid.UUID, order *grpcclient.OrderSnapshot) error {
	var tx *domain.PaymentTransaction
	err := c.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		t, err := u.Transactions().GetByID(ctx, txID)
		if err != nil {
			return err
		}
		if t == nil {
			return fmt.Errorf("payment tx not found: %s", txID)
		}
		tx = t
		return nil
	})
	if err != nil {
		return err
	}
	if tx.PaydocID == nil {
		return fmt.Errorf("missing click_paydoc_id on transaction %s", tx.ID)
	}
	if order == nil {
		return fmt.Errorf("order snapshot is nil for transaction %s", tx.ID)
	}

	items := make([]map[string]any, 0, len(order.Items))
	for _, it := range order.Items {
		ikpu := c.fiscalCfg.DefaultIKPU
		if it.IKPU != "" {
			ikpu = it.IKPU
		}
		pkgCode := c.fiscalCfg.PackageCode
		if it.PackageCode != "" {
			pkgCode = it.PackageCode
		}
		vatPct := c.fiscalCfg.VATPercent
		if it.VATPercent > 0 {
			vatPct = int(it.VATPercent)
		}
		name := it.ProductName
		if name == "" {
			name = "Товар"
		}
		if len([]rune(name)) > 63 {
			name = string([]rune(name)[:63])
		}
		unitTiyin := it.UnitPrice
		lineTiyin := it.UnitPrice * int64(it.Quantity)
		itemObj := map[string]any{
			"Name":        name,
			"SPIC":        ikpu,
			"PackageCode": pkgCode,
			"GoodPrice":   unitTiyin,
			"Price":       lineTiyin,
			"Amount":      it.Quantity,
			"VAT":         CalculateVAT(lineTiyin, vatPct),
			"VATPercent":  vatPct,
		}
		if c.fiscalCfg.TIN != "" {
			itemObj["CommissionInfo"] = map[string]any{"TIN": c.fiscalCfg.TIN}
		}
		items = append(items, itemObj)
	}

	serviceID, _ := strconv.Atoi(c.clickCfg.ServiceID)
	reqBody := map[string]any{
		"service_id":     serviceID,
		"payment_id":     *tx.PaydocID,
		"items":          items,
		"received_ecash": 0,
		"received_cash":  0,
		"received_card":  tx.AmountTiyin,
	}
	payloadBytes, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	stamp := strconv.FormatInt(time.Now().Unix(), 10)
	h := sha1.Sum([]byte(stamp + c.clickCfg.SecretKey))
	authHeader := fmt.Sprintf("%s:%s:%s", c.clickCfg.MerchantUserID, hex.EncodeToString(h[:]), stamp)

	url := fmt.Sprintf("%s/payment/ofd_data/submit_items", c.clickCfg.APIURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payloadBytes))
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Auth", authHeader)

	resp, err := c.httpClient.Do(req)
	var answer map[string]any
	ok := false
	if err != nil {
		answer = map[string]any{"failed": err.Error()}
	} else {
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			_ = json.Unmarshal(raw, &answer)
			if code, exists := answer["error_code"]; exists {
				if num, okNum := code.(float64); okNum && num == 0 {
					ok = true
				}
			} else {
				ok = true
			}
		} else {
			answer = map[string]any{"http": resp.StatusCode, "body": string(raw)}
		}
	}

	fiscalData := map[string]any{
		"sent_at": time.Now().UTC().Format(time.RFC3339),
		"ok":      ok,
		"items":   items,
		"answer":  answer,
	}
	return c.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		return u.Transactions().UpdateFiscalData(ctx, tx.ID, fiscalData)
	})
}

func CalculateVAT(amountTiyin int64, vatPercent int) int64 {
	if vatPercent <= 0 || amountTiyin <= 0 {
		return 0
	}
	denom := int64(100 + vatPercent)
	return (amountTiyin*int64(vatPercent) + denom/2) / denom
}
