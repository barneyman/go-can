package main

import (
	"encoding/gob"
	"go-can/internal/canbus/canbus_archiver"
	"log"
	"os"
	"time"

	"github.com/go-daq/canbus"
)

func init() {
	gob.Register(canbus.Frame{})
	gob.Register(canbus_archiver.TimeStampedFrame{})

}

type shutdownRequest struct {
	Mandatory bool // think - battery voltage too low, you MUST exit
	Seconds   int  // how many seconds until i shutdown
}

// func handlePower(canbus_exit_channel chan string) error {

// 	err := rpio.Open()

// 	if err != nil {
// 		return err
// 	}

// 	defer rpio.Close()

// 	ctx := context.Background()

// 	rdb := redis.NewClient(&redis.Options{
// 		Addr:     "localhost:6379",
// 		Password: "", // no password set
// 		DB:       0,  // use default DB
// 	})

// 	for retry := 0; retry < 15; retry++ {
// 		_, err = rdb.Ping(ctx).Result()
// 		if err != nil {
// 			time.Sleep(time.Second * 2)
// 			log.Print("Trying to ping redis again")
// 		} else {
// 			break
// 		}

// 	}

// 	if err != nil {
// 		return err
// 	}

// 	defer rdb.Close()

// 	redissub := rdb.Subscribe(ctx, "shutdown_deny")

// 	defer redissub.Close()

// 	ignitionPin := rpio.Pin(12)
// 	latchPin := rpio.Pin(25)

// 	ignitionPin.Mode(rpio.Input)
// 	latchPin.Mode(rpio.Output)

// 	latchPin.High()

// 	ignStateChannel := make(chan rpio.State)

// 	timeBetweenIGNchecks := time.Millisecond * 250

// 	go func() {

// 		previousIgnState := rpio.High

// 		for {
// 			ignState := ignitionPin.Read()

// 			if previousIgnState != ignState {
// 				log.Printf("ign switched from %v to %v", previousIgnState, ignState)
// 				previousIgnState = ignState
// 				// send it on
// 				ignStateChannel <- ignState
// 			}

// 			time.Sleep(timeBetweenIGNchecks)

// 		}

// 	}()

// 	timeBeforeShutdown := 5
// 	timeBeforeQuery := timeBeforeShutdown

// 	// allow us to fake timeouts during test data creation
// 	if os.Getenv("SHUTDOWN_IN_SECONDS") != "" {
// 		timeBeforeQuery, err = strconv.Atoi(os.Getenv("SHUTDOWN_IN_SECONDS"))
// 	}

// 	// sanity check
// 	if timeBeforeQuery == 0 || err != nil {
// 		timeBeforeQuery = timeBeforeShutdown
// 	}

// 	for {

// 		// create stopped, benign timers
// 		queryTimer := time.NewTimer(time.Minute)
// 		queryTimer.Stop()

// 		shutdownTimer := time.NewTimer(time.Minute)
// 		shutdownTimer.Stop()

// 		for {
// 			select {
// 			case ignState := <-ignStateChannel:
// 				if ignState == rpio.Low {
// 					// ign off, ask everybody if it's ok to shutdown in queryTimer time
// 					log.Print("Ign turned off, starting query timer")
// 					queryTimer.Reset(time.Second * time.Duration(timeBeforeQuery))
// 				} else {
// 					log.Print("Ign turned on, killing all timers")
// 					// we're back on, cancel all timers
// 					queryTimer.Stop()
// 					shutdownTimer.Stop()
// 				}

// 			case <-queryTimer.C:
// 				// craft the request
// 				sdr := shutdownRequest{Mandatory: false, Seconds: timeBeforeShutdown}
// 				jsonData, _ := json.Marshal(sdr)
// 				log.Print("Requesting permission to shutdown ...")
// 				err = rdb.Publish(ctx, "shutdown", string(jsonData)).Err()
// 				if err != nil {
// 					log.Print(err)
// 				}

// 				// restart the timer - if i don't hear from anyone ....
// 				log.Print("waiting for any responses ...")
// 				shutdownTimer.Reset(time.Second * time.Duration(timeBeforeShutdown))

// 			case <-shutdownTimer.C:

// 				log.Print("Shutdown timer expired, stopping canbus")

// 				// tell can to bail gracefully
// 				canbus_exit_channel <- "canbus-end"
// 				time.Sleep(time.Second)

// 				log.Print("proceeding to system shutdown request")
// 				// proceed to shutdown
// 				return nil

// 			case <-redissub.Channel():
// 				// redis has sent a message
// 				log.Print("shutdown deferred")
// 				shutdownTimer.Stop()
// 				log.Print("shutdown timer reset")
// 				queryTimer.Reset(time.Second * time.Duration(timeBeforeQuery))
// 			}

// 		}

// 	}
// }

func main() {

	// Open or create the log file in append mode
	file, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	log.SetOutput(file)

	log.Println("Application starting")
	startedAt := time.Now()

	app := NewApp()
	err = app.Init()
	if err != nil {
		log.Fatal(err)
	}

	err = app.Run()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Application exiting, runtime:", time.Since(startedAt))
}
