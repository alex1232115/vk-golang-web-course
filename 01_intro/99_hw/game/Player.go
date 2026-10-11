package main

import (
	"fmt"
	"slices"
)

type Player struct {
	id              int
	currentLocation Location
	inventory       []string
	hasBackPack     bool
}

func (pl *Player) takeItem(th string) string {
	currentLocation := pl.currentLocation.GetBase()
	if val, isExist := currentLocation.things[th]; !isExist || val == 0 {
		return "нет такого"
	}
	if !pl.hasBackPack {
		return "некуда класть"
	}

	if currentLocation.things[th] == 1 {
		delete(currentLocation.things, th)
	} else {
		currentLocation.things[th]--
	}

	pl.inventory = append(pl.inventory, th)
	return fmt.Sprintf("предмет добавлен в инвентарь: %s", th)

}

func (pl *Player) goToNextLocation(destination string) string {
	location := pl.currentLocation.GetBase()

	if location.name == destination {
		return "ты уже здесь."
	}

	newLocation, exists := Locations[destination]
	if !exists {
		return "такой локации не существует"
	}

	if !slices.Contains(location.destination, destination) {
		return "нет пути в " + destination
	}
	message, isAvailable := newLocation.isAvailable()
	if isAvailable {
		pl.currentLocation = newLocation
	}
	return message
}

func (pl *Player) wearItem(item string) string {
	if item == backpackItem {
		pl.hasBackPack = true
		location := pl.currentLocation.GetBase()
		delete(location.things, item)
	}
	return "вы надели: " + item
}

func (pl *Player) useItems(item string, subject string) string {
	inventory := pl.inventory
	if !slices.Contains(inventory, item) {
		return "нет предмета в инвентаре - " + item
	}

	location := pl.currentLocation.GetBase()
	if _, isExists := location.objects[subject]; !isExists {
		return cannotApplyMessage
	}
	return pl.currentLocation.Apply(item, subject)
}
