package notification

import (
	"html/template"
	"strings"
	"time"
)

var jakarta = time.FixedZone("WIB", 7*60*60)

var paymentTemplate = template.Must(template.New("payment").Parse(`<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Petunjuk Pembayaran Pesanan</title>
  <link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Plus+Jakarta+Sans:wght@400;600;700&display=swap">
</head>
<body style="margin:0;padding:0;background:#f4f1ea;font-family:'Plus Jakarta Sans',Arial,Helvetica,sans-serif;">
  <table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="background:#f4f1ea;padding:24px 12px;">
    <tr>
      <td align="center">
        <table role="presentation" width="600" cellpadding="0" cellspacing="0" style="width:600px;max-width:600px;background:#ffffff;border:1px solid #e4ddd0;border-radius:12px;overflow:hidden;font-family:'Plus Jakarta Sans',Arial,Helvetica,sans-serif;color:#1c1915;">
          <tr>
            <td style="padding:20px 24px;background:#1f3d32;color:#f7f4ee;">
              <div style="font-size:14px;font-weight:700;">Concertic</div>
              <div style="margin-top:8px;font-size:20px;font-weight:700;">Petunjuk Pembayaran Pesanan</div>
            </td>
          </tr>
          <tr>
            <td style="padding:24px;">
              <p style="margin:0 0 16px;font-size:15px;line-height:1.5;">Terima kasih telah melakukan pesanan di Concertic. Mohon selesaikan pembayaran sebelum batas akhir di bawah ini.</p>
              <table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="border:1px solid #e4ddd0;border-radius:10px;">
                <tr>
                  <td style="padding:16px;">
                    <div style="font-size:13px;color:#6b645b;">No. pesanan</div>
                    <div style="margin-top:4px;font-size:15px;">{{.OrderID}}</div>
                    <div style="margin-top:16px;font-size:13px;color:#6b645b;">Event</div>
                    <div style="margin-top:4px;font-size:15px;">{{.Events}}</div>
                    <div style="margin-top:16px;font-size:13px;color:#6b645b;">Batas akhir pembayaran</div>
                    <div style="margin-top:4px;font-size:16px;font-weight:700;">{{.ExpiresAt}}</div>
                    <div style="margin-top:16px;font-size:13px;color:#6b645b;">Metode pembayaran</div>
                    <div style="margin-top:4px;font-size:15px;">{{.PaymentMethod}}</div>
                    <div style="margin-top:16px;font-size:13px;color:#6b645b;">Kode pembayaran</div>
                    <div style="margin-top:4px;font-family:Consolas,Courier New,monospace;font-size:15px;word-break:break-all;">{{.PaymentCode}}</div>
                    <div style="margin-top:16px;font-size:13px;color:#6b645b;">Jumlah yang harus dibayar</div>
                    <div style="margin-top:4px;font-size:20px;font-weight:700;">{{.TotalPrice}}</div>
                  </td>
                </tr>
              </table>
              <div style="margin-top:20px;font-size:13px;color:#6b645b;">Detail pesanan</div>
              <table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="margin-top:8px;font-size:14px;border-collapse:collapse;">
                <tr style="color:#6b645b;text-align:left;">
                  <th style="padding:8px 0;font-weight:700;">Event</th>
                  <th style="padding:8px 0;font-weight:700;">Tiket</th>
                  <th style="padding:8px 0;font-weight:700;">Jumlah</th>
                  <th style="padding:8px 0;font-weight:700;text-align:right;">Subtotal</th>
                </tr>
                {{range .Items}}
                <tr>
                  <td style="padding:8px 0;border-top:1px solid #e4ddd0;">{{.Event}}</td>
                  <td style="padding:8px 0;border-top:1px solid #e4ddd0;">{{.Name}}</td>
                  <td style="padding:8px 0;border-top:1px solid #e4ddd0;">{{.Quantity}}</td>
                  <td style="padding:8px 0;border-top:1px solid #e4ddd0;text-align:right;">{{.Subtotal}}</td>
                </tr>
                {{end}}
              </table>
            </td>
          </tr>
          <tr>
            <td style="padding:8px 24px 24px;">
              <p style="margin:16px 0 0;padding-top:16px;border-top:1px solid #e4ddd0;font-size:13px;line-height:1.5;color:#6b645b;">Pesanan akan dibatalkan secara otomatis jika pembayaran tidak dilakukan hingga batas waktu.</p>
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>
`))

type paymentData struct {
	OrderID       string
	ExpiresAt     string
	PaymentMethod string
	PaymentCode   string
	TotalPrice    string
	Events        string
	Items         []paymentItem
	WhenLabel     string
	AmountLabel   string
	Title         string
	Heading       string
}

type paymentItem struct {
	Event    string
	Name     string
	Quantity int
	Subtotal string
}

func jakartaTime(at time.Time) string {
	local := at.In(jakarta)
	months := [...]string{
		"Januari", "Februari", "Maret", "April", "Mei", "Juni",
		"Juli", "Agustus", "September", "Oktober", "November", "Desember",
	}

	return local.Format("2") + " " + months[local.Month()-1] + " " + local.Format("2006, 15.04") + " WIB"
}

func jakartaDate(at *time.Time) string {
	if at == nil {
		return ""
	}

	local := at.In(jakarta)
	months := [...]string{
		"Januari", "Februari", "Maret", "April", "Mei", "Juni",
		"Juli", "Agustus", "September", "Oktober", "November", "Desember",
	}

	return local.Format("2") + " " + months[local.Month()-1] + " " + local.Format("2006") + " WIB"
}

func rupiah(raw string) string {
	digits := strings.TrimSpace(raw)
	if digits == "" {
		digits = "0"
	}

	n := len(digits)
	var amount strings.Builder
	amount.WriteString("Rp")
	for i := 0; i < n; i++ {
		if i > 0 && (n-i)%3 == 0 {
			amount.WriteByte('.')
		}
		amount.WriteByte(digits[i])
	}

	return amount.String()
}
