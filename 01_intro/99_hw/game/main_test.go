package main

import (
	"testing"
)

const (
	corridorDescription  = "ничего интересного. можно пройти - кухня, комната, улица"
	lookAroundCommand    = "осмотреться"
	goToCorridorCommand  = "идти коридор"
	goToRoomCommand      = "идти комната"
	takeKeysCommand      = "взять ключи"
	useKeysOnDoorCommand = "применить ключи дверь"
	goToStreetCommand    = "идти улица"
)

type gameCase struct {
	step    int
	command string
	answer  string
}

var game0cases = [][]gameCase{
	[]gameCase{
		{1, lookAroundCommand, "ты находишься на кухне, на столе: чай, надо собрать рюкзак и идти в универ. можно пройти - коридор"}, // действие осмотреться
		{2, goToCorridorCommand, corridorDescription}, // действие идти
		{3, goToRoomCommand, "ты в своей комнате. можно пройти - коридор"},
		{4, lookAroundCommand, "на столе: ключи, конспекты, на стуле: рюкзак. можно пройти - коридор"},
		{5, "надеть рюкзак", "вы надели: рюкзак"},                   // действие надеть
		{6, takeKeysCommand, "предмет добавлен в инвентарь: ключи"}, // действие взять
		{7, "взять конспекты", "предмет добавлен в инвентарь: конспекты"},
		{8, goToCorridorCommand, corridorDescription},
		{9, useKeysOnDoorCommand, "дверь открыта"}, // действие применить
		{10, goToStreetCommand, "на улице весна. можно пройти - домой"},
	},

	[]gameCase{
		{1, lookAroundCommand, "ты находишься на кухне, на столе: чай, надо собрать рюкзак и идти в универ. можно пройти - коридор"},
		{2, "завтракать", "неизвестная команда"},   // придётся топать в универ голодным :(
		{3, goToRoomCommand, "нет пути в комната"}, // через стены ходить нельзя
		{4, goToCorridorCommand, corridorDescription},
		{5, useKeysOnDoorCommand, "нет предмета в инвентаре - ключи"},
		{6, goToRoomCommand, "ты в своей комнате. можно пройти - коридор"},
		{7, lookAroundCommand, "на столе: ключи, конспекты, на стуле: рюкзак. можно пройти - коридор"},
		{8, takeKeysCommand, "некуда класть"}, // надо взять рюкзак сначала
		{9, "надеть рюкзак", "вы надели: рюкзак"},
		{10, lookAroundCommand, "на столе: ключи, конспекты. можно пройти - коридор"}, // состояние изменилось
		{11, takeKeysCommand, "предмет добавлен в инвентарь: ключи"},
		{12, "взять телефон", "нет такого"},                                    // неизвестный предмет
		{13, takeKeysCommand, "нет такого"},                                    // предмета уже нет в комнате - мы его взяли
		{14, lookAroundCommand, "на столе: конспекты. можно пройти - коридор"}, // состояние изменилось
		{15, "взять конспекты", "предмет добавлен в инвентарь: конспекты"},
		{16, lookAroundCommand, "пустая комната. можно пройти - коридор"}, // состояние изменилось
		{17, goToCorridorCommand, corridorDescription},
		{18, "идти кухня", "кухня, ничего интересного. можно пройти - коридор"},
		{19, lookAroundCommand, "ты находишься на кухне, на столе: чай, надо идти в универ. можно пройти - коридор"}, // состояние изменилось
		{20, goToCorridorCommand, corridorDescription},
		{21, goToStreetCommand, "дверь закрыта"},                             // условие не удовлетворено
		{22, useKeysOnDoorCommand, "дверь открыта"},                          // состояние изменилось
		{23, "применить телефон шкаф", "нет предмета в инвентаре - телефон"}, // нет предмета
		{24, "применить ключи шкаф", "не к чему применить"},                  // предмет есть, но применить его к этому нельзя
		{25, goToStreetCommand, "на улице весна. можно пройти - домой"},
	},
}

func TestGame0(t *testing.T) {
	for caseNum, commands := range game0cases {
		initGame()
		for _, item := range commands {
			answer := handleCommand(item.command)
			if answer != item.answer {
				t.Error("case:", caseNum, item.step,
					"\n\tcmd:", item.command,
					"\n\tresult:  ", answer,
					"\n\texpected:", item.answer)
			}
		}
	}
}
