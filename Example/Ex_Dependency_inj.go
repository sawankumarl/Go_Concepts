package main

/*import "fmt"

type NotiferI interface {
	notify(message string)
}

type EmailService struct{}
type SmsService struct{}

func (e EmailService) notify(message string) { fmt.Println("Email Service call", message) }

func (s SmsService) notify(message string) { fmt.Println("Sms Service call", message) }

type NotifierService struct {
	Notifer NotiferI
}

func (NS NotifierService) SendNotification(message string) {
	NS.Notifer.notify(message)
}

func main() {
	emailObj := EmailService{}
	smsObj := SmsService{}

	emailNotification := NotifierService{Notifer: emailObj}
	smsNotification := NotifierService{Notifer: smsObj}

	emailNotification.SendNotification("Hello via Email!")
	smsNotification.SendNotification("Hello via SMS!")

}
*/
