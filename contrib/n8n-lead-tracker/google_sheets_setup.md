# Google Sheets CRM Kurulum Kılavuzu

## 1. Google Sheets Yapısı

### "Leads" Sayfası — Sütun Düzeni

| Sütun | Başlık                | Tür       | Açıklama                                      |
|-------|-----------------------|-----------|-----------------------------------------------|
| A     | ID                    | Metin     | Otomatik üretilen benzersiz ID (LEAD-xxx)     |
| B     | Ad Soyad              | Metin     | Müşteri adı soyadı                            |
| C     | Email                 | Metin     | Email adresi                                  |
| D     | Telefon               | Metin     | Telefon numarası                              |
| E     | Şirket                | Metin     | Şirket adı                                    |
| F     | Kaynak                | Metin     | Lead kaynağı (Web Formu, LinkedIn, vb.)       |
| G     | Durum                 | Açılır    | Pipeline aşaması (aşağıya bakın)              |
| H     | Öncelik               | Açılır    | Yüksek / Orta / Düşük                        |
| I     | Notlar                | Metin     | Serbest notlar                                |
| J     | Atanan Kişi           | Metin     | Sorumlu satış temsilcisi                      |
| K     | Oluşturulma Tarihi    | Tarih/Saat| ISO 8601 formatında                           |
| L     | Güncelleme Tarihi     | Tarih/Saat| Son güncelleme zamanı                         |
| M     | Takip Tarihi          | Tarih     | Planlanan takip tarihi                        |
| N     | Anlaşma Değeri (₺)    | Sayı      | Potansiyel anlaşma tutarı                     |
| O     | Etiketler             | Metin     | Virgülle ayrılmış etiketler                   |

### Durum Değerleri (Veri Doğrulama Listesi)
```
Yeni
İletişime Geçildi
Nitelikli
Teklif Verildi
Müzakere
Kazanıldı
Kaybedildi
Beklemede
```

### Öncelik Değerleri
```
Yüksek
Orta
Düşük
```

---

## 2. Google Sheets Oluşturma Adımları

1. [Google Sheets](https://sheets.google.com) açın → **Yeni Boş Sayfa**
2. Sayfanın adını **"Leads"** olarak değiştirin (alt sekme)
3. **1. satıra** yukarıdaki başlıkları girin (A1:O1)
4. Başlık satırını dondurun: **Görünüm → Satırları Dondur → 1 satır**
5. G sütununa veri doğrulama ekleyin:
   - G2:G1000 seçin → **Veri → Veri Doğrulama**
   - Kriter: **Listeden** → yukarıdaki durum değerlerini girin
6. H sütununa öncelik doğrulaması ekleyin (aynı şekilde)
7. URL'den **Spreadsheet ID**'yi kopyalayın:
   ```
   https://docs.google.com/spreadsheets/d/[SPREADSHEET_ID]/edit
   ```

---

## 3. Google API Kimlik Bilgileri

### OAuth2 Kurulumu
1. [Google Cloud Console](https://console.cloud.google.com) → Yeni Proje
2. **API ve Hizmetler → Kitaplık** → "Google Sheets API" etkinleştir
3. **API ve Hizmetler → Kimlik Bilgileri** → OAuth 2.0 İstemci Kimliği oluştur
4. n8n'de **Kimlik Bilgileri → Google Sheets OAuth2** ekle
5. Client ID ve Secret'ı girin → Yetkilendirin

---

## 4. n8n Ortam Değişkenleri

n8n instance'ınızda aşağıdaki environment variable'ları ayarlayın:

```bash
# Google Sheets
GOOGLE_SHEET_ID=your_spreadsheet_id_here

# Slack Kanalları
SLACK_CHANNEL_HIGH_PRIORITY=#acil-leadler
SLACK_CHANNEL_LEADS=#yeni-leadler
SLACK_CHANNEL_REPORTS=#crm-raporlar

# Email
FROM_EMAIL=crm@sirketiniz.com
```

---

## 5. n8n Workflow Kurulumu

1. n8n'i açın → **Workflows → Import from File**
2. `workflow.json` dosyasını yükleyin
3. **Google Sheets** node'larında kimlik bilgilerini seçin
4. **Slack** node'larında Slack API kimlik bilgilerini seçin
5. **Email** node'unda SMTP kimlik bilgilerini seçin
6. Workflow'u **Aktif** edin

### Webhook URL'leri
Workflow aktif edildikten sonra:
- **Yeni Lead:** `POST https://n8n.sirketiniz.com/webhook/lead-webhook`
- **Lead Güncelle:** `PATCH https://n8n.sirketiniz.com/webhook/lead-update`

---

## 6. Go Client Kullanımı

```go
package main

import (
    "fmt"
    "log"

    leadtracker "github.com/bearer/bearer/contrib/n8n-lead-tracker"
)

func main() {
    // Client oluştur
    cfg := leadtracker.DefaultConfig("https://n8n.sirketiniz.com")
    cfg.DefaultSource = "Web Sitesi"
    cfg.DefaultPriority = leadtracker.PriorityMedium
    cfg.DefaultAssignedTo = "Satış Ekibi"
    client := leadtracker.NewClient(cfg)

    // Yeni lead gönder
    resp, err := client.SubmitLead(&leadtracker.Lead{
        Name:      "Ayşe Kaya",
        Email:     "ayse.kaya@firma.com",
        Phone:     "+90 532 123 4567",
        Company:   "Kaya Teknoloji A.Ş.",
        Source:    "LinkedIn",
        Priority:  leadtracker.PriorityHigh,
        DealValue: 75000,
        Tags:      []string{"enterprise", "saas"},
        Notes:     "CEO ile görüşme talep etti",
    })
    if err != nil {
        log.Fatalf("Lead gönderilemedi: %v", err)
    }
    fmt.Printf("Lead kaydedildi: %s\n", resp.LeadID)

    // Lead durumunu güncelle
    updateResp, err := client.UpdateLead(&leadtracker.LeadUpdateRequest{
        ID:           resp.LeadID,
        Status:       leadtracker.StatusContacted,
        Notes:        "İlk görüşme yapıldı, demo planlandı",
        FollowUpDate: "2026-06-01",
        DealValue:    80000,
    })
    if err != nil {
        log.Fatalf("Lead güncellenemedi: %v", err)
    }
    fmt.Printf("Lead güncellendi: %s\n", updateResp.Message)

    // HTTP sunucusu olarak kullan (web uygulamaları için)
    handler := client.HTTPHandler()
    log.Println("Lead API sunucusu :8080'de başlatılıyor...")
    log.Fatal(http.ListenAndServe(":8080", handler))
}
```

### HTTP API Kullanımı (curl örnekleri)

```bash
# Yeni lead oluştur
curl -X POST http://localhost:8080/leads \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Mehmet Yıldız",
    "email": "mehmet@example.com",
    "phone": "+90 555 987 6543",
    "company": "Yıldız Holding",
    "source": "Referans",
    "priority": "Yüksek",
    "dealValue": 120000,
    "tags": ["kurumsal", "acil"],
    "notes": "Genel müdür yönlendirmesi"
  }'

# Lead güncelle
curl -X PATCH http://localhost:8080/leads/LEAD-1716384000000 \
  -H "Content-Type: application/json" \
  -d '{
    "status": "Teklif Verildi",
    "dealValue": 135000,
    "followUpDate": "2026-06-15",
    "notes": "Teklif emaili gönderildi"
  }'
```

---

## 7. Pipeline Akışı

```
Yeni Lead Gelir
      │
      ▼
[Webhook Tetiklenir]
      │
      ▼
[Doğrulama & Normalizasyon]
      │
      ▼
[Google Sheets'e Kaydet]
      │
      ▼
[Bildirim Hazırla]
      │
      ├─ Yüksek Öncelik? ──► [Slack #acil-leadler]
      │                              │
      └─ Normal ──────────► [Slack #yeni-leadler]
                                     │
                                     ▼
                          [Müşteriye Onay Emaili]
                                     │
                                     ▼
                          [Webhook 201 Yanıtı]

Günlük 00:00'da:
[Zamanlayıcı] → [Sheets'ten Oku] → [Rapor Oluştur] → [Slack #crm-raporlar]
```

---

## 8. Özelleştirme İpuçları

- **Yeni kaynak eklemek:** workflow.json'daki `source` alanına yeni değerler ekleyin
- **Email şablonu:** `Onay Emaili Gönder` node'undaki HTML'i düzenleyin  
- **Rapor saati:** `Günlük Rapor Tetikleyici` node'unda cron ifadesini değiştirin
- **Ek alanlar:** Sheets'e yeni sütun ekleyin ve workflow'daki mapping'i güncelleyin
- **CRM entegrasyonu:** HubSpot/Salesforce node'ları ekleyerek senkronize edin
