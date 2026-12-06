package main

import (
	"flag"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"schej.it/server/db"
	"schej.it/server/logger"
	"schej.it/server/models"
	"schej.it/server/routes"
	"schej.it/server/slackbot"
	"schej.it/server/utils"

	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "schej.it/server/docs"
)

// @title Schej.it API
// @version 1.0
// @description This is the API for Schej.it!

// @host localhost:3002/api

func init() {
	mime.AddExtensionType(".css", "text/css")
	mime.AddExtensionType(".js", "application/javascript")
	mime.AddExtensionType(".svg", "image/svg+xml")
	mime.AddExtensionType(".woff", "font/woff")
	mime.AddExtensionType(".woff2", "font/woff2")
	mime.AddExtensionType(".ttf", "font/ttf")
	mime.AddExtensionType(".json", "application/json")
	mime.AddExtensionType(".map", "application/json")
}

func main() {
	// Set release flag
	release := flag.Bool("release", false, "Whether this is the release version of the server")
	flag.Parse()
	if *release {
		os.Setenv("GIN_MODE", "release")
		gin.SetMode(gin.ReleaseMode)
	} else {
		os.Setenv("GIN_MODE", "debug")
	}

	// Init logfile
	logFile, err := os.OpenFile("logs.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	gin.DefaultWriter = io.MultiWriter(logFile, os.Stdout)

	// Init logger
	logger.Init(logFile)

	// Load .env variables
	loadDotEnv()

	// Init router
	router := gin.New()

	// Only read the client IP from X-Forwarded-For when the request comes from our reverse proxy,
	// otherwise clients could spoof it (the IP is used for rate limiting)
	if err := router.SetTrustedProxies(getTrustedProxies()); err != nil {
		log.Fatal(err)
	}

	router.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		var statusColor, methodColor, resetColor string
		if param.IsOutputColor() {
			statusColor = param.StatusCodeColor()
			methodColor = param.MethodColor()
			resetColor = param.ResetColor()
		}

		if param.Latency > time.Minute {
			param.Latency = param.Latency.Truncate(time.Second)
		}
		return fmt.Sprintf("%v |%s %3d %s| %13v | %15s |%s %-7s %s %#v\n%s",
			param.TimeStamp.Format("2006/01/02 15:04:05"),
			statusColor, param.StatusCode, resetColor,
			param.Latency,
			param.ClientIP,
			methodColor, param.Method, resetColor,
			param.Path,
			param.ErrorMessage,
		)
	}))
	router.Use(gin.Recovery())

	// Cors
	corsOrigins := os.Getenv("CORS_ORIGINS")
	if corsOrigins == "" {
		corsOrigins = "http://localhost:8080,https://salata.wiet.pl"
	}
	router.Use(cors.New(cors.Config{
		AllowOrigins:     strings.Split(corsOrigins, ","),
		AllowMethods:     []string{"GET", "POST", "PATCH", "PUT", "DELETE"},
		AllowHeaders:     []string{"Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Init database
	closeConnection := db.Init()
	defer closeConnection()

	// Session
	store := cookie.NewStore([]byte(os.Getenv("SESSION_SECRET")))
	router.Use(sessions.Sessions("session", store))

	// Init routes
	apiRouter := router.Group("/api")
	routes.InitAuth(apiRouter)
	routes.InitUser(apiRouter)
	routes.InitUsers(apiRouter)
	routes.InitEvents(apiRouter)
	routes.InitAnalytics(apiRouter)
	routes.InitFolders(apiRouter)
	slackbot.InitSlackbot(apiRouter)

	frontendDist := os.Getenv("FRONTEND_DIST")
	if frontendDist == "" {
		frontendDist = "./frontend/dist"
		if _, err := os.Stat(frontendDist); os.IsNotExist(err) {
			frontendDist = "../frontend/dist"
		}
	}

	err = filepath.WalkDir(frontendDist, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && d.Name() != "index.html" {
			// Get the path relative to frontendDist
			relPath, err := filepath.Rel(frontendDist, path)
			if err != nil || relPath == "" || relPath == "." {
				return nil
			}
			router.StaticFile(fmt.Sprintf("/%s", relPath), path)
		}
		return nil
	})
	if err != nil {
		logger.StdErr.Printf("Warning: failed to walk frontend dist: %s", err)
	}

	indexPath := filepath.Join(frontendDist, "index.html")
	if _, err := os.Stat(indexPath); err != nil {
		logger.StdErr.Printf("Warning: index.html not found at %s", indexPath)
	}
	// index.html jest wczytywany przy każdym żądaniu (a nie raz przy starcie),
	// żeby po przebudowie frontendu backend od razu podawał nowy plik
	// z aktualnymi nazwami plików JS/CSS, bez restartu.
	router.NoRoute(noRouteHandler(indexPath))

	// Init swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	// Run server
	if os.Getenv("NODE_ENV") == "staging" {
		router.Run(":3003")
	} else {
		router.Run(":3002")
	}
}

// Load .env variables
func loadDotEnv() {
	err := godotenv.Load(".env")
	if err != nil {
		// .env file is optional - env vars can be passed directly (e.g., via Docker)
		logger.StdOut.Println("No .env file found, using environment variables")
	}

	// Validate session secret
	validateSessionSecret()
}

// validateSessionSecret ensures SESSION_SECRET is set and meets security requirements
func validateSessionSecret() {
	secret := os.Getenv("SESSION_SECRET")

	if secret == "" {
		logger.StdErr.Panicln("SESSION_SECRET environment variable is required but not set")
	}

	// Minimum 32 characters for adequate security (256 bits)
	if len(secret) < 32 {
		logger.StdErr.Panicln("SESSION_SECRET must be at least 32 characters long")
	}
}

// Returns the IPs/CIDRs of the reverse proxies allowed to set X-Forwarded-For. Defaults to loopback
// and private ranges, which covers a proxy on the same host or Docker network
func getTrustedProxies() []string {
	if proxies := os.Getenv("TRUSTED_PROXIES"); proxies != "" {
		return utils.Map(strings.Split(proxies, ","), strings.TrimSpace)
	}
	return []string{"127.0.0.1", "::1", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"}
}

func noRouteHandler(indexPath string) gin.HandlerFunc {
	return func(c *gin.Context) {
		params := gin.H{}
		path := c.Request.URL.Path

		// Discord, Messenger itp. wymagają pełnego adresu obrazka (z domeną), a nie /img/...
		scheme := "http"
		if c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https" {
			scheme = "https"
		}
		baseURL := fmt.Sprintf("%s://%s", scheme, c.Request.Host)
		params["ogImage"] = baseURL + "/img/ogImage.png"

		// Determine meta tags based off URL
		if match := regexp.MustCompile(`\/e\/(\w+)`).FindStringSubmatchIndex(path); match != nil {
			// /e/:eventId
			eventId := path[match[2]:match[3]]
			event := db.GetEventByEitherId(eventId)

			if event != nil {
				title := fmt.Sprintf("%s - Sałata WRSS WIET", event.Name)
				params["title"] = title

				// W podglądzie linku dodatkowo terminy, np. "eKawa (10.12 – 14.12.2026) - Sałata WRSS WIET"
				ogTitle := title
				if datesText := eventDatesText(event); datesText != "" {
					ogTitle = fmt.Sprintf("%s (%s) - Sałata WRSS WIET", event.Name, datesText)
				}
				params["ogTitle"] = ogTitle

				// Opis w podglądzie linku (Discord, Messenger itp.)
				description := "Zaznacz, kiedy masz czas, a Sałata znajdzie termin pasujący całej grupie."
				if eventDescription := strings.Join(strings.Fields(utils.Coalesce(event.Description)), " "); eventDescription != "" {
					description = truncateText(eventDescription, 200)
				}
				params["description"] = description
				params["ogDescription"] = description

				if len(utils.Coalesce(event.When2meetHref)) > 0 {
					params["ogImage"] = baseURL + "/img/when2meetOgImage2.png"
				}
			}
		}

		tmpl, err := template.ParseFiles(indexPath)
		if err != nil {
			logger.StdErr.Printf("Failed to load %s: %s", indexPath, err)
			c.String(http.StatusServiceUnavailable, "Frontend niedostępny")
			return
		}
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.Header("Cache-Control", "no-cache")
		c.Status(http.StatusOK)
		if err := tmpl.Execute(c.Writer, params); err != nil {
			logger.StdErr.Printf("Failed to render %s: %s", indexPath, err)
		}
	}
}

func splitPath(path string) []string {
	dir, last := filepath.Split(path)
	if dir == "" {
		return []string{last}
	}
	return append(splitPath(filepath.Clean(dir)), last)
}


// truncateText truncates a string to a maximum length, adding an ellipsis if it was truncated
func truncateText(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return strings.TrimSpace(string(runes[:max])) + "…"
}

// Zwraca krótki opis terminów sałaty do podglądu linku:
// konkretne daty -> "10.12 – 14.12.2026" (albo "10.12.2026" dla jednego dnia),
// sałaty tygodniowe i grupy -> dni tygodnia, np. "Pn, Śr, Pt".
func eventDatesText(event *models.Event) string {
	if len(event.Dates) == 0 {
		return ""
	}

	warsaw, err := time.LoadLocation("Europe/Warsaw")
	if err != nil {
		warsaw = time.UTC
	}
	daysOnly := event.DaysOnly != nil && *event.DaysOnly

	toTime := func(d primitive.DateTime) time.Time {
		if daysOnly {
			// Sałaty "tylko daty" są zapisane jako północ UTC danego dnia
			return d.Time().UTC()
		}
		return d.Time().In(warsaw)
	}

	// Sałaty tygodniowe i grupy: daty są umowne (czerwiec 2018), liczy się tylko dzień tygodnia
	if event.Type == models.DOW || event.Type == models.GROUP {
		names := []string{"Nd", "Pn", "Wt", "Śr", "Cz", "Pt", "Sb"}
		seen := map[time.Weekday]bool{}
		days := []time.Weekday{}
		for _, d := range event.Dates {
			weekday := toTime(d).Weekday()
			if !seen[weekday] {
				seen[weekday] = true
				days = append(days, weekday)
			}
		}
		// Kolejność od poniedziałku do niedzieli
		sort.Slice(days, func(i, j int) bool {
			return (days[i]+6)%7 < (days[j]+6)%7
		})
		parts := make([]string, len(days))
		for i, weekday := range days {
			parts[i] = names[weekday]
		}
		return strings.Join(parts, ", ")
	}

	// Konkretne daty: zakres od pierwszego do ostatniego dnia
	first := toTime(event.Dates[0])
	last := first
	for _, d := range event.Dates[1:] {
		t := toTime(d)
		if t.Before(first) {
			first = t
		}
		if t.After(last) {
			last = t
		}
	}

	if first.Format("2006-01-02") == last.Format("2006-01-02") {
		return first.Format("2.01.2006")
	}
	if first.Year() == last.Year() {
		return first.Format("2.01") + " – " + last.Format("2.01.2006")
	}
	return first.Format("2.01.2006") + " – " + last.Format("2.01.2006")
}
