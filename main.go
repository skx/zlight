package main

import (
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"github.com/skx/ziglib"
)

const (
	switchName = "4-way-switch"
	groupName  = "lighting"
)

func main() {
	broker := os.Getenv("MQTT_BROKER")
	if broker == "" {
		broker = "tcp://cube.my.flat:1883"
	}

	client, err := ziglib.Connect(ziglib.Config{
		Broker:         broker,
		ConnectTimeout: 5 * time.Second,
		RequestTimeout: 5 * time.Second,
	})
	if err != nil {
		log.Fatalf("Connect to Zigbee2MQTT: %v", err)
	}
	defer client.Close()

	topic := client.Prefix() + "/" + switchName

	log.Printf("Listening for button events on %s", topic)

	token := client.MQTT().Subscribe(topic, 1, func(
		_ mqtt.Client,
		msg mqtt.Message,
	) {
		var event struct {
			Action string `json:"action"`
		}

		if err := json.Unmarshal(msg.Payload(), &event); err != nil {
			log.Printf("Invalid event payload: %v", err)
			return
		}

		action := strings.ToLower(event.Action)

		var state string

		switch {
		case strings.HasSuffix(action, "_single"):
			state = "ON"

		case strings.HasSuffix(action, "_double"):
			state = "OFF"

		default:
			return
		}

		log.Printf(
			"Button event: %s -> %s",
			action,
			state,
		)

		payload, err := json.Marshal(map[string]string{
			"state": state,
		})
		if err != nil {
			log.Printf("Encode command: %v", err)
			return
		}

		groupTopic := client.Prefix() + "/" + groupName + "/set"

		publish := client.MQTT().Publish(
			groupTopic,
			1,
			false,
			payload,
		)

		if !publish.WaitTimeout(5 * time.Second) {
			log.Printf("Publish to %s timed out", groupTopic)
			return
		}

		if err := publish.Error(); err != nil {
			log.Printf("Publish to %s failed: %v", groupTopic, err)
			return
		}

		log.Printf("Sent %s to group %s", state, groupName)
	})

	if !token.WaitTimeout(5 * time.Second) {
		log.Fatal("Subscription timed out")
	}

	if err := token.Error(); err != nil {
		log.Fatalf("Subscribe to %s: %v", topic, err)
	}

	log.Println("Switch automation running")

	// Keep running until interrupted.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	log.Println("Shutting down")
}
