package business

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"slavpanel/app/api/models"
	"slavpanel/app/database"
	"slavpanel/app/foundation/config"
	"time"
)

type ReminderScheduler struct {
	db     *database.DB
	config *config.App
}

func NewReminderScheduler(db *database.DB, conf *config.App) *ReminderScheduler {
	return &ReminderScheduler{
		db:     db,
		config: conf,
	}
}

func (rs *ReminderScheduler) Start() {
	ticker := time.NewTicker(1 * time.Minute)
	go func() {
		for range ticker.C {
			rs.checkAndSendReminders()
		}
	}()
}

// checks for due reminders and sends WhatsApp messages
func (rs *ReminderScheduler) checkAndSendReminders() {
	reminders, err := rs.db.GetDueReminders(1 * time.Minute)
	if err != nil {
		log.Println("Error fetching due reminders:", err)
		return
	}

	for _, reminder := range reminders {

		message := rs.constructReminderMessage(reminder)

		err := rs.sendWhatsAppMessage(message)
		if err != nil {
			log.Printf("Failed to send WhatsApp message for reminder ID %d: %v", reminder.ID, err)
			continue
		}

		err = rs.db.MarkReminderAsSent(reminder.ID)
		if err != nil {
			log.Printf("Failed to update reminder status for ID %d: %v", reminder.ID, err)
		}
	}
}

func (rs *ReminderScheduler) constructReminderMessage(reminder models.Reminder) string {
	eventTime := reminder.ParsedTime
	timeUntilEvent := eventTime.Sub(time.Now())

	hoursUntilEvent := int(timeUntilEvent.Hours())
	minutesUntilEvent := int(timeUntilEvent.Minutes()) % 60

	var timeStr string
	if hoursUntilEvent > 0 {
		timeStr = fmt.Sprintf("%d hours", hoursUntilEvent)
		if minutesUntilEvent > 0 {
			timeStr += fmt.Sprintf(" and %d minutes", minutesUntilEvent)
		}
	} else if minutesUntilEvent > 0 {
		timeStr = fmt.Sprintf("%d minutes", minutesUntilEvent)
	} else {
		timeStr = "now"
	}

	return fmt.Sprintf("Reminder for event: %s, starting in %s.", reminder.Title, timeStr)
}

func (rs *ReminderScheduler) sendWhatsAppMessage(message string) error {
	apiKey := rs.config.CallmebotAPI
	phoneNumber := rs.config.PhoneNumber

	baseURL := "https://api.callmebot.com/whatsapp.php"

	params := url.Values{}
	params.Add("phone", phoneNumber)
	params.Add("text", message)
	params.Add("apikey", apiKey)

	fullURL := fmt.Sprintf("%s?%s", baseURL, params.Encode())

	resp, err := http.Get(fullURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to send message, status code: %d", resp.StatusCode)
	}

	return nil
}
