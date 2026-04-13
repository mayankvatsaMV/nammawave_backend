package services

import (
	"fmt"
	"net/smtp"
	"os"
)

func SendEmailOTP(toEmail, otp string) error {

	fromEmail := os.Getenv("EMAIL")
	appPassword := os.Getenv("EMAIL_PASS")
	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort := os.Getenv("SMTP_PORT")

	subject := "🔐 NammaWave OTP Verification"

	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
  <style>
    body {
      font-family: Arial, sans-serif;
      background-color: #0f172a;
      color: #ffffff;
      text-align: center;
      padding: 20px;
    }
    .container {
      background-color: #1e293b;
      padding: 30px;
      border-radius: 10px;
      max-width: 400px;
      margin: auto;
    }
    .logo {
      font-size: 22px;
      font-weight: bold;
      margin-bottom: 10px;
      color: #38bdf8;
    }
    .otp {
      font-size: 32px;
      font-weight: bold;
      margin: 20px 0;
      letter-spacing: 5px;
      color: #22c55e;
    }
    .footer {
      font-size: 12px;
      color: #94a3b8;
      margin-top: 20px;
    }
  </style>
</head>
<body>
  <div class="container">
    <div class="logo">🌊 NammaWave</div>
    <h2>Verify Your Account</h2>
    <p>Your OTP code is:</p>
    
    <div class="otp">%s</div>
    
    <p>This code will expire in <b>2 minutes</b>.</p>
    <p>If you didn’t request this, you can safely ignore this email.</p>

    <div class="footer">
      Stay connected. Discover what's happening around you.
    </div>
  </div>
</body>
</html>
`, otp)

	message := []byte(
		"From: NammaWave <" + fromEmail + ">\r\n" +
			"To: " + toEmail + "\r\n" +
			"Subject: " + subject + "\r\n" +
			"MIME-version: 1.0;\r\n" +
			"Content-Type: text/html; charset=\"UTF-8\";\r\n\r\n" +
			body,
	)
	auth := smtp.PlainAuth("", fromEmail, appPassword, smtpHost)

	return smtp.SendMail(
		smtpHost+":"+smtpPort,
		auth,
		fromEmail,
		[]string{toEmail},
		message,
	)
}
