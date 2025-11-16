package controller

import (
	"log"
	"net/http"
	"slavpanel/app/api/models"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func (c *Controller) Calendar(ctx *gin.Context) {
	userID := ctx.GetInt("user_id")

	// Get month and year from query parameters, default to current month and year
	monthParam := ctx.Query("month")
	yearParam := ctx.Query("year")

	var month, year int
	var err error

	if monthParam == "" || yearParam == "" {
		now := time.Now()
		month = int(now.Month())
		year = now.Year()
	} else {
		month, err = strconv.Atoi(monthParam)
		if err != nil || month < 1 || month > 12 {
			month = int(time.Now().Month())
		}
		year, err = strconv.Atoi(yearParam)
		if err != nil {
			year = time.Now().Year()
		}
	}

	reminders, err := c.DB.GetRemindersByUserID(userID)
	if err != nil {
		log.Println("Error fetching reminders:", err)
		ctx.HTML(http.StatusInternalServerError, "error", gin.H{"message": "Unable to load calendar"})
		return
	}

	// Organize reminders by date
	remindersByDate := make(map[string][]models.Reminder)
	for _, reminder := range reminders {
		dateStr := reminder.Date.Format("2006-01-02")
		remindersByDate[dateStr] = append(remindersByDate[dateStr], reminder)
	}

	weeks := generateCalendarWeeks(year, month, remindersByDate)

	ctx.HTML(http.StatusOK, "calendar", gin.H{
		"Title":            "Calendar",
		"IsLoggedIn":       ctx.GetBool("IsLoggedIn"),
		"IsAdmin":          ctx.GetBool("IsAdmin"),
		"Username":         ctx.GetString("Username"),
		"Weeks":            weeks,
		"CurrentMonth":     month,
		"CurrentYear":      year,
		"CurrentMonthName": time.Month(month).String(),
		"PrevMonth":        getPrevMonth(month, year).Month,
		"PrevYear":         getPrevMonth(month, year).Year,
		"NextMonth":        getNextMonth(month, year).Month,
		"NextYear":         getNextMonth(month, year).Year,
	})
}

func (c *Controller) NewReminder(ctx *gin.Context) {
	date := ctx.Query("date")
	ctx.HTML(http.StatusOK, "new_reminder", gin.H{
		"Title": "Add Reminder",
		"Date":  date,
	})
}

func (c *Controller) CreateReminder(ctx *gin.Context) {
	userID := ctx.GetInt("user_id")

	title := ctx.PostForm("title")
	description := ctx.PostForm("description")
	dateStr := ctx.PostForm("date")
	timeStr := ctx.PostForm("time")
	sendText := ctx.PostForm("send_text") == "on"

	// Parse date and time separately
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		ctx.HTML(http.StatusBadRequest, "error", gin.H{"message": "Invalid date format"})
		return
	}

	reminder := models.Reminder{
		UserID:      userID,
		Title:       title,
		Description: description,
		Date:        date,
		Time:        timeStr,
		SendText:    sendText,
	}

	err = c.DB.CreateReminder(reminder)
	if err != nil {
		log.Println("Error creating reminder:", err)
		ctx.HTML(http.StatusInternalServerError, "error", gin.H{"message": "Unable to create reminder"})
		return
	}

	ctx.Redirect(http.StatusSeeOther, "/calendar")
}

type Day struct {
	Day       int
	Date      string
	Reminders []models.Reminder
}

type Week struct {
	Days []Day
}

func generateCalendarWeeks(year, month int, remindersByDate map[string][]models.Reminder) []Week {
	firstOfMonth := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	firstWeekday := firstOfMonth.Weekday()

	// Start from the Sunday before the first day of the month
	startDate := firstOfMonth.AddDate(0, 0, -int(firstWeekday))

	weeks := []Week{}
	for week := 0; week < 6; week++ {
		days := []Day{}
		for day := 0; day < 7; day++ {
			currentDate := startDate.AddDate(0, 0, week*7+day)
			dateStr := currentDate.Format("2006-01-02")
			dayReminders := remindersByDate[dateStr]

			days = append(days, Day{
				Day:       currentDate.Day(),
				Date:      dateStr,
				Reminders: dayReminders,
			})
		}
		weeks = append(weeks, Week{Days: days})
	}
	return weeks
}

type MonthYear struct {
	Month int
	Year  int
}

func getPrevMonth(month, year int) MonthYear {
	if month == 1 {
		return MonthYear{Month: 12, Year: year - 1}
	}
	return MonthYear{Month: month - 1, Year: year}
}

func getNextMonth(month, year int) MonthYear {
	if month == 12 {
		return MonthYear{Month: 1, Year: year + 1}
	}
	return MonthYear{Month: month + 1, Year: year}
}
