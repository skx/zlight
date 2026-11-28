package main

import (
	"encoding/json"
	"flag"
	"fmt"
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

// Connect to MQTT, retrying a bunch of times if we see failure.
func connectMQTT(config ziglib.Config) (*ziglib.Client, error) {
	delay := 2 * time.Second
	count := 1
	max := 10
	for count < max {
		log.Printf("Connecting to MQTT broker attempt %d/%d...", count, max)

		c, err := ziglib.Connect(config)
		if err == nil {
			return c, nil
		}

		log.Printf("MQTT connection failed: %v", err)
		log.Printf("Retrying in %s...", delay)

		time.Sleep(delay)

		count++
	}
	return nil, fmt.Errorf("failed to connect to MQ after %d attempts", count)
}

func main() {

	// MQ Host
	host := "cube.my.flat"
	if os.Getenv("MQ_HOST") != "" {
		host = os.Getenv("MQ_HOST")
	}

	// Define command-line flags.
	mq_host := flag.String("mq-host", host, "The MQ host address")
	mq_port := flag.Int("mq-port", 1883, "The MQ host port.")
	mq_user := flag.String("mq-user", "", "The username to authenticate to the queue with")
	mq_pass := flag.String("mq-pass", "", "The password to authenticate to the queue with")

	flag.Parse()

	// Where we connect
	mqUri := fmt.Sprintf("tcp://%s:%d/", *mq_host, *mq_port)

	// connect
	client, err := connectMQTT(ziglib.Config{
		Broker:   mqUri,
		ClientID: "zigbee-webserver",
		Username: *mq_user,
		Password: *mq_pass,
	})

	if err != nil {
		log.Fatalf("MQTT connection failed: %v", err)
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
