package logger

import (
	"os"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"
)

type Config struct {
	Output string `mapstructure:"output"`
	Format string `mapstructure:"format"`
	Level  string `mapstructure:"level"`
}

// CustomFormatter add formatter of a timezone
type CustomFormatter struct {
	log.Formatter
}

// Format formats a date in log entry to be in Sofia Timezone
func (f CustomFormatter) Format(e *log.Entry) ([]byte, error) {
	//init the loc
	loc, _ := time.LoadLocation("Europe/Sofia")
	e.Time = e.Time.In(loc)
	return f.Formatter.Format(e)
}

// Init initialization of logging format
func Init(config Config) {

	// log.Println(settings)
	//Set logging output
	if strings.TrimSpace(config.Output) != "" {
		file, err := os.OpenFile(config.Output, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			log.Fatal(err)
		}
		log.SetOutput(file)
	}

	//set logging format
	switch config.Format {
	case "text":
		log.SetFormatter(CustomFormatter{&log.TextFormatter{
			TimestampFormat: "2006-01-02 15:04:05.999999999",
			DisableColors:   true,
		}})
	case "json":
		log.SetFormatter(CustomFormatter{&log.JSONFormatter{
			TimestampFormat:   "2006-01-02 15:04:05.999999999",
			DisableHTMLEscape: true,
		}})
	default:
		log.SetFormatter(CustomFormatter{&log.TextFormatter{
			TimestampFormat: "2006-01-02 15:04:05.999999999",
		}})
	}

	//set logging level
	switch config.Level {
	case "trace":
		log.SetLevel(log.TraceLevel)
	case "debug":
		log.SetLevel(log.DebugLevel)
	case "info":
		log.SetLevel(log.InfoLevel)
	case "warn":
		log.SetLevel(log.WarnLevel)
	default:
		log.SetLevel(log.DebugLevel)
	}
}
