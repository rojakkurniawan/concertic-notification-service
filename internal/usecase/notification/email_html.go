package notification

import (
	"html/template"
	"strings"

	"github.com/rojakkurniawan/concertic-notification-service/internal/entity"
	"github.com/skip2/go-qrcode"
)

func qrPNG(code string) ([]byte, error) {
	return qrcode.Encode(code, qrcode.Medium, 160)
}

type ticketsData struct {
	OrderID string
	Groups  []concertBlock
}

type concertBlock struct {
	EventName string
	Tickets   []ticketBlock
}

type ticketBlock struct {
	Name    string
	ValidOn string
	People  []ticketPerson
}

type ticketPerson struct {
	Name      string
	Code      string
	ContentID string
}

type oneTicketData struct {
	EventName  string
	TicketName string
	ValidOn    string
	Name       string
	Code       string
	ContentID  string
	OrderID    string
}

func ticketGroups(order entity.PaidOrder) ([]concertBlock, map[string][]byte, error) {
	images := map[string][]byte{}
	var groups []concertBlock
	index := map[string]int{}

	for _, item := range order.Items {
		at, ok := index[item.EventName]
		if !ok {
			at = len(groups)
			index[item.EventName] = at
			groups = append(groups, concertBlock{EventName: item.EventName})
		}

		block := ticketBlock{Name: item.TicketName, ValidOn: jakartaDate(item.ValidOn)}
		for _, attendee := range item.Attendees {
			code := strings.TrimSpace(attendee.Code)
			if code == "" {
				continue
			}

			id := "ticket-" + code
			if _, exists := images[id]; !exists {
				png, err := qrPNG(code)
				if err != nil {
					return nil, nil, err
				}
				images[id] = png
			}

			block.People = append(block.People, ticketPerson{Name: attendee.Name, Code: code, ContentID: id})
		}

		if len(block.People) > 0 {
			groups[at].Tickets = append(groups[at].Tickets, block)
		}
	}

	return groups, images, nil
}

const mailHead = `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>{{.Title}}</title>
  <link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Plus+Jakarta+Sans:wght@400;600;700&display=swap">
</head>
<body style="margin:0;padding:0;background:#ffffff;font-family:'Plus Jakarta Sans',Arial,Helvetica,sans-serif;">
  <table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="background:#ffffff;padding:24px 12px;">
    <tr>
      <td align="center">
        <table role="presentation" width="600" cellpadding="0" cellspacing="0" style="width:600px;max-width:600px;background:#ffffff;border:1px solid #e4ddd0;border-radius:12px;overflow:hidden;font-family:'Plus Jakarta Sans',Arial,Helvetica,sans-serif;color:#1c1915;">
          <tr>
            <td style="padding:20px 24px;background:#1f3d32;color:#f7f4ee;">
              <div style="font-size:14px;font-weight:700;">Concertic</div>
              <div style="margin-top:8px;font-size:20px;font-weight:700;">{{.Heading}}</div>
            </td>
          </tr>
          <tr>
            <td style="padding:24px 24px 8px;">`

const mailFoot = `</td></tr></table></td></tr></table></body></html>`

const amountCard = `
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="border:1px solid #e4ddd0;border-radius:10px;">
  <tr><td style="padding:16px;">
    <div style="font-size:13px;color:#6b645b;">No. pesanan</div>
    <div style="margin-top:4px;font-size:15px;">{{.OrderID}}</div>
    <div style="margin-top:16px;font-size:13px;color:#6b645b;">Event</div>
    <div style="margin-top:4px;font-size:15px;">{{.Events}}</div>
    <div style="margin-top:16px;font-size:13px;color:#6b645b;">{{.WhenLabel}}</div>
    <div style="margin-top:4px;font-size:16px;font-weight:700;">{{.ExpiresAt}}</div>
    <div style="margin-top:16px;font-size:13px;color:#6b645b;">Metode pembayaran</div>
    <div style="margin-top:4px;font-size:15px;">{{.PaymentMethod}}</div>
    <div style="margin-top:16px;font-size:13px;color:#6b645b;">Kode pembayaran</div>
    <div style="margin-top:4px;font-family:Consolas,Courier New,monospace;font-size:15px;word-break:break-all;">{{.PaymentCode}}</div>
    <div style="margin-top:16px;font-size:13px;color:#6b645b;">{{.AmountLabel}}</div>
    <div style="margin-top:4px;font-size:20px;font-weight:700;">{{.TotalPrice}}</div>
  </td></tr>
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
</table>`

var expiredTemplate = template.Must(template.New("expired").Parse(mailHead + `
<p style="margin:0 0 16px;font-size:15px;line-height:1.5;">Pembayaran tidak diterima hingga batas akhir. Pesanan ini dibatalkan.</p>
` + amountCard + `
</td></tr>
<tr><td style="padding:8px 24px 24px;">
<p style="margin:16px 0 0;padding-top:16px;border-top:1px solid #e4ddd0;font-size:13px;line-height:1.5;color:#6b645b;">Untuk mendapat tiket, buat pesanan baru dan selesaikan pembayaran sebelum batas akhir.</p>
` + mailFoot))

var invoiceTemplate = template.Must(template.New("invoice").Parse(mailHead + `
<p style="margin:0 0 16px;font-size:15px;line-height:1.5;">Pembayaran pesanan Anda telah diterima.</p>
` + amountCard + `
</td></tr>
<tr><td style="padding:8px 24px 24px;">
<p style="margin:16px 0 0;padding-top:16px;border-top:1px solid #e4ddd0;font-size:13px;line-height:1.5;color:#6b645b;">Tiket dikirim dalam email terpisah. Simpan email ini sebagai bukti pembayaran.</p>
` + mailFoot))

var ticketsTemplate = template.Must(template.New("tickets").Parse(`<!DOCTYPE html>
<html lang="id"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Tiket Pesanan</title>
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Plus+Jakarta+Sans:wght@400;600;700&display=swap">
</head>
<body style="margin:0;padding:0;background:#ffffff;font-family:'Plus Jakarta Sans',Arial,Helvetica,sans-serif;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="background:#ffffff;padding:24px 12px;"><tr><td align="center">
<table role="presentation" width="600" cellpadding="0" cellspacing="0" style="width:600px;max-width:600px;background:#ffffff;border:1px solid #e4ddd0;border-radius:12px;overflow:hidden;font-family:'Plus Jakarta Sans',Arial,Helvetica,sans-serif;color:#1c1915;">
<tr><td style="padding:20px 24px;background:#1f3d32;color:#f7f4ee;"><div style="font-size:14px;font-weight:700;">Concertic</div><div style="margin-top:8px;font-size:20px;font-weight:700;">Tiket Pesanan</div></td></tr>
<tr><td style="padding:24px 24px 8px;">
<p style="margin:0 0 16px;font-size:15px;line-height:1.5;">Tunjukkan kode tiket saat masuk.</p>
<div style="font-size:13px;color:#6b645b;">No. pesanan</div>
<div style="margin-top:4px;font-size:15px;">{{.OrderID}}</div>
{{range .Groups}}
<div style="margin-top:16px;font-size:13px;color:#6b645b;">Event</div>
<div style="margin-top:4px;font-size:18px;font-weight:700;">{{.EventName}}</div>
{{range .Tickets}}
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="margin-top:16px;border:1px solid #e4ddd0;border-radius:10px;">
<tr><td style="padding:16px 16px 12px;border-bottom:1px solid #e4ddd0;"><div style="font-size:15px;font-weight:700;">{{.Name}}</div><div style="margin-top:4px;font-size:13px;color:#6b645b;">Berlaku pada {{.ValidOn}}</div></td></tr>
{{range .People}}
<tr><td style="padding:16px;border-top:1px solid #e4ddd0;" align="center"><div style="font-size:14px;">{{.Name}}</div><img src="cid:{{.ContentID}}" width="160" height="160" alt="{{.Code}}" style="display:block;margin:12px auto 0;border:0;"><div style="margin-top:8px;font-family:Consolas,Courier New,monospace;font-size:16px;font-weight:700;">{{.Code}}</div></td></tr>
{{end}}
</table>
{{end}}{{end}}
</td></tr>
<tr><td style="padding:8px 24px 24px;"><p style="margin:16px 0 0;padding-top:16px;border-top:1px solid #e4ddd0;font-size:13px;line-height:1.5;color:#6b645b;">Satu kode berlaku untuk satu orang. Simpan email ini sampai hari konser.</p></td></tr>
</table></td></tr></table></body></html>`))

var oneTicketTemplate = template.Must(template.New("one").Parse(`<!DOCTYPE html>
<html lang="id"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Tiket Anda</title>
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Plus+Jakarta+Sans:wght@400;600;700&display=swap">
</head>
<body style="margin:0;padding:0;background:#ffffff;font-family:'Plus Jakarta Sans',Arial,Helvetica,sans-serif;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="background:#ffffff;padding:24px 12px;"><tr><td align="center">
<table role="presentation" width="600" cellpadding="0" cellspacing="0" style="width:600px;max-width:600px;background:#ffffff;border:1px solid #e4ddd0;border-radius:12px;overflow:hidden;font-family:'Plus Jakarta Sans',Arial,Helvetica,sans-serif;color:#1c1915;">
<tr><td style="padding:20px 24px;background:#1f3d32;color:#f7f4ee;"><div style="font-size:14px;font-weight:700;">Concertic</div><div style="margin-top:8px;font-size:20px;font-weight:700;">Tiket Anda</div></td></tr>
<tr><td style="padding:24px 24px 8px;">
<p style="margin:0 0 16px;font-size:15px;line-height:1.5;">Tunjukkan kode tiket ini saat masuk.</p>
<div style="font-size:13px;color:#6b645b;">Event</div>
<div style="margin-top:4px;font-size:18px;font-weight:700;">{{.EventName}}</div>
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="margin-top:16px;border:1px solid #e4ddd0;border-radius:10px;">
<tr><td style="padding:16px 16px 12px;border-bottom:1px solid #e4ddd0;"><div style="font-size:15px;font-weight:700;">{{.TicketName}}</div><div style="margin-top:4px;font-size:13px;color:#6b645b;">Berlaku pada {{.ValidOn}}</div></td></tr>
<tr><td style="padding:16px;" align="center">
<div style="font-size:14px;">{{.Name}}</div>
<img src="cid:{{.ContentID}}" width="160" height="160" alt="{{.Code}}" style="display:block;margin:12px auto 0;border:0;">
<div style="margin-top:8px;font-family:Consolas,Courier New,monospace;font-size:16px;font-weight:700;">{{.Code}}</div>
<div style="margin-top:12px;font-size:13px;color:#6b645b;">No. pesanan</div>
<div style="margin-top:4px;font-size:14px;">{{.OrderID}}</div>
</td></tr></table>
</td></tr>
<tr><td style="padding:8px 24px 24px;"><p style="margin:16px 0 0;padding-top:16px;border-top:1px solid #e4ddd0;font-size:13px;line-height:1.5;color:#6b645b;">Satu kode berlaku untuk satu orang. Simpan email ini sampai hari konser.</p></td></tr>
</table></td></tr></table></body></html>`))
