package main

import (
	"strings"
)

/*
	код писать в этом файле
	наверняка у вас будут какие-то структуры с методами, глобальные переменные ( тут можно ), функции
*/

const (
	streetName         = "улица"
	kitchenName        = "кухня"
	cannotApplyMessage = "не к чему применить"
	backpackItem       = "рюкзак"
	corridorName       = "коридор"
	roomName           = "комната"
)

type params []string

var Commands = make(map[string]func(params) string)
var Locations map[string]Location

var player Player

func main() {
	/*
		в этой функции можно ничего не писать,
		но тогда у вас не будет работать через go run main.go
		очень круто будет сделать построчный ввод команд тут, хотя это и не требуется по заданию
	*/

	initGame()

	_ = handleCommand("some command")
}

/*
эта функция инициализирует игровой мир - все комнаты
если что-то было - оно корректно перезатирается
*/
func initGame() {
	initLocation()
	player = Player{id: 1, currentLocation: Locations[kitchenName]}
	initCommands()
}

func initCommands() {
	Commands["осмотреться"] = lookAround
	Commands["идти"] = goTo
	Commands["надеть"] = wear
	Commands["взять"] = take
	Commands["применить"] = use
}

func initLocation() {
	var door = &Door{}

	var corridor = &Corridor{
		baseLocation: baseLocation{
			name:        corridorName,
			destination: []string{kitchenName, roomName, streetName},
			objects:     map[string]struct{}{"дверь": {}},
		},
		door: door,
	}

	kitchen := &Kitchen{
		baseLocation{
			name: kitchenName,
			things: map[string]int{
				"чай": 1,
			},
			destination: []string{corridorName},
		},
	}

	room := &Room{
		baseLocation{
			name: roomName,
			things: map[string]int{
				"ключи":      1,
				"конспекты":  1,
				backpackItem: 1,
			},
			destination: []string{corridorName},
		},
	}

	street := &Street{
		baseLocation: baseLocation{
			name:        streetName,
			destination: []string{"домой"},
		},
		door: door,
	}

	Locations = map[string]Location{
		kitchenName:  kitchen,
		streetName:   street,
		corridorName: corridor,
		roomName:     room,
		"домой":      corridor,
	}
}

/*
данная функция принимает команду от "пользователя"
и наверняка вызывает какой-то другой метод или функцию у "мира" - списка комнат
*/
func handleCommand(command string) string {
	splitArr := strings.Split(command, " ")
	action := splitArr[0]

	f, isExist := Commands[action]
	if isExist {
		return f(splitArr[1:])
	}
	return "неизвестная команда"
}

func lookAround(_ params) (answer string) {
	currentLocation := player.currentLocation
	return currentLocation.GetInfo()
}

func take(p params) string {
	if len(p) != 1 {
		return "invalid params for take method"
	}
	return player.takeItem(p[0])
}

func goTo(p params) (answer string) {
	if len(p) != 1 {
		return "invalid params for go method"
	}

	destination := p[0]
	return player.goToNextLocation(destination)
}

func use(p params) string {
	if len(p) != 2 {
		return "invalid params for use method"
	}
	return player.useItems(p[0], p[1])
}

func wear(p params) string {
	if len(p) != 1 {
		return "invalid params for wear method"
	}
	return player.wearItem(p[0])
}
