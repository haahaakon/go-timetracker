package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

var id = 0

type timestampModel struct {
	startTime time.Time
	endTime   time.Time
}

type timeModel struct {
	id          int
	description string
	timespent   float32
	timestamps  []timestampModel
}
type timeArrayModel []timeModel

func (model timeArrayModel) getTimeModelFromId(id int) (*timeModel, error) {
	for i := range model {
		if model[i].id == id {
			return &model[i], nil
		}
	}
	return nil, errors.New("could not find timemodel from ID")
}

func (model *timeModel) addNewTimestamp() {
	model.timestamps = append(model.timestamps, timestampModel{
		startTime: time.Now(),
	})
}
func (model *timeModel) endTimestamp() {
	model.timestamps[len(model.timestamps)-1].endTime = time.Now()
}

func getNextAvailableId() int {
	id = id + 1
	return id
}

func main() {

	timespent := timeArrayModel{}
	var currentWorkOrder *timeModel
	fmt.Println("Skriv inn hva du jobber med. Bruk eksisterende ID med :<id>) Gå ut av applikasjonen med exit")
	for {

		for _, v := range timespent {
			fmt.Printf("ID: %d: %s", v.id, v.description)
			for k, v := range v.timestamps {
				fmt.Printf("%d, s: %s, e: %s\n", k, v.startTime.Format("15:04:05"), v.endTime.Format("15:04:05"))
			}
			fmt.Printf("\n")
		}

		reader := bufio.NewReader(os.Stdin)
		fmt.Print("# ")
		text, _ := reader.ReadString('\n')
		if currentWorkOrder != nil {
			currentWorkOrder.endTimestamp()
		}

		if strings.Contains(text, "exit") {
			break
		}

		if strings.Contains(text, ":") {
			selectId, err := strconv.Atoi(strings.Split(strings.Split(text, ":")[1], ("\n"))[0])
			if err != nil {
				fmt.Printf("Could not parse ID in input!\n")
			}
			var err2 error
			currentWorkOrder, err2 = timespent.getTimeModelFromId(selectId)
			if err2 != nil {
				fmt.Println(err2.Error())
			}
			currentWorkOrder.addNewTimestamp()
		} else {
			currentWorkOrder = &timeModel{
				id:          getNextAvailableId(),
				description: text,
				timespent:   0,
				timestamps:  make([]timestampModel, 0),
			}
			currentWorkOrder.addNewTimestamp()
			timespent = append(timespent, *currentWorkOrder)
		}

	}

	for _, v := range timespent {
		fmt.Printf("ID: %d: %s", v.id, v.description)
		for k, v := range v.timestamps {
			fmt.Printf("%d, s: %s, e: %s\n", k, v.startTime.Format("15:04:05"), v.endTime.Format("15:04:05"))
		}
		fmt.Printf("\n")
	}
}
