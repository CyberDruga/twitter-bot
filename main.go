package main

import (
	"encoding/json"
	"github.com/charmbracelet/log"
	"net/http"
	"slices"
	"strings"
	"time"

	_ "github.com/CyberDruga/twitter-bot/src/args"
	// "github.com/CyberDruga/twitter-bot/src/cache"
	"github.com/CyberDruga/twitter-bot/src/config"
	"github.com/CyberDruga/twitter-bot/src/discord"
	_ "github.com/CyberDruga/twitter-bot/src/logger"
	"github.com/CyberDruga/twitter-bot/src/models"
	"github.com/gorilla/websocket"
)

const (
	URL        = "wss://ws.twitterapi.io/twitter/tweet/websocket"
	CACHE_FILE = ".cache"
)

func main() {
	for {
		doIt()
		time.Sleep(5 * time.Minute)
	}
}

func doIt() {
	conf, err := config.LoadConfig("./config.toml")

	if err != nil {
		panic("Error: " + err.Error())
	}

	// if err := cache.LoadCache(".cache"); err != nil {
	// 	panic("Error: " + err.Error())
	// }

	// trap.Trap(func() { cache.SaveCache(CACHE_FILE) }, syscall.SIGTERM, syscall.SIGINT)

	headers := http.Header{}

	headers.Add("x-api-key", conf.ApiToken)

	con, _, err := websocket.DefaultDialer.Dial(URL, headers)

	if err != nil {
		log.Fatal("Error: " + err.Error())
	}

	for {
		_, bytes, err := con.ReadMessage()

		if err != nil {
			// cache.SaveCache(CACHE_FILE)
			log.Error("Connection error", "Error", err.Error())
			return
		}

		var message models.WebsocketMessage

		json.Unmarshal(bytes, &message)

		log.Info(
			"",
			"ruleID", message.RuleId,
			"eventType", message.EventType,
			"tweets", len(message.Tweets),
		)

		if message.EventType != "tweet" {
			continue
		}

		if len(message.Tweets) == 0 {
			continue
		}

		slices.Reverse(message.Tweets)

		log.Debug("Processing rules", "Rules", len(conf.Rules))

		for _, rule := range conf.Rules {
			go HandleTweets(rule, message)
		}

	}
}

func HandleTweets(rule config.Rule, message models.WebsocketMessage) {

	var err error

	log.Debug("Processing rule " + message.RuleId)
	defer log.Debug("End processing rule", "Error", err, "rule", rule, "message", message)

	if message.RuleId != rule.RuleId {
		return
	}

	first := true

	// cache.Lock()
	// defer cache.Unlock()
	// defer cache.SaveCache(CACHE_FILE)

	for _, tweet := range message.Tweets {

		// if slices.Contains(*cache.Tweets, tweet) {
		// 	log.Debug("Found in cache, ignoring.")
		// 	continue
		// }

		if strings.TrimSpace(tweet.Url) == "" {
			log.Warn("Message contains white spaces, ignoring.", "tweet", tweet)
			continue
		}

		if first && rule.Message != "" {
			err = discord.SendWebhookMessage(rule.WebhookUrl, rule.Message)

			if err != nil {
				log.Error("Webhook error", "Error", err.Error())
			}

			first = false
		}

		msg := strings.Replace(tweet.Url, "x.com", "fixupx.com", 1)

		err = discord.SendWebhookMessage(rule.WebhookUrl, msg)

		if err != nil {
			log.Error("Webhook error", "Error", err.Error())
		}

		// cache.AddTweet(tweet)

		time.Sleep(1 * time.Second)

	}

}
