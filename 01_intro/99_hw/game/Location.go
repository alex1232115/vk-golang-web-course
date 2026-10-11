package main

import (
	"fmt"
	"slices"
	"strings"
)

type Location interface {
	GetInfo() string
	GetBase() *baseLocation
	isAvailable() (string, bool)
	Apply(item, subject string) string
}

type baseLocation struct {
	name        string
	things      map[string]int
	destination []string
	objects     map[string]struct{}
}

func (l *baseLocation) GetBase() *baseLocation {
	return l
}

func (l *baseLocation) GetInfo() string {
	return ""
}

func (l *baseLocation) isAvailable() (message string, isAvailable bool) {
	return "", true
}

func (l *baseLocation) Apply(item, subject string) string {
	return cannotApplyMessage
}

func (l *baseLocation) GetDestinationsInfo() string {
	if len(l.destination) == 0 {
		return ""
	}
	return "можно пройти - " + strings.Join(l.destination, ", ")
}

type Room struct {
	baseLocation
}

func (r *Room) GetInfo() string {
	var things []string
	var hasBackPack bool

	for k := range r.things {
		if k != backpackItem {
			things = append(things, k)
		} else {
			hasBackPack = true
		}
	}

	if len(things) == 0 {
		return "пустая комната. " + r.GetDestinationsInfo()
	}
	slices.Sort(things)
	if hasBackPack {
		return fmt.Sprintf("на столе: %s, на стуле: рюкзак. %s", strings.Join(things, ", "), r.GetDestinationsInfo())
	}
	return fmt.Sprintf("на столе: %s. %s", strings.Join(things, ", "), r.GetDestinationsInfo())
}

func (r *Room) isAvailable() (message string, isAvailable bool) {
	return "ты в своей комнате. " + r.GetDestinationsInfo(), true
}

type Kitchen struct {
	baseLocation
}

func (kitchen *Kitchen) GetInfo() string {
	things := make([]string, 0, len(kitchen.things))
	for k := range kitchen.things {
		things = append(things, k)
	}
	slices.Sort(things)

	if !player.hasBackPack {
		return fmt.Sprintf(
			"ты находишься на кухне, на столе: %s, надо собрать рюкзак и идти в универ. %s",
			strings.Join(things, ", "),
			kitchen.GetDestinationsInfo())
	}

	return fmt.Sprintf(
		"ты находишься на кухне, на столе: %s, надо идти в универ. %s",
		strings.Join(things, ", "),
		kitchen.GetDestinationsInfo())
}

func (kitchen *Kitchen) isAvailable() (message string, isAvailable bool) {
	return "кухня, ничего интересного. " + kitchen.GetDestinationsInfo(), true
}

type Door struct {
	isOpen bool
}

type Corridor struct {
	baseLocation
	door *Door
}

func (corridor *Corridor) GetInfo() string {
	return "ничего интересного. " + corridor.GetDestinationsInfo()
}

func (corridor *Corridor) isAvailable() (message string, isAvailable bool) {
	return "ничего интересного. " + corridor.GetDestinationsInfo(), true
}

func (corridor *Corridor) Apply(item, subject string) string {
	if item != "ключи" || subject != "дверь" {
		return cannotApplyMessage
	}
	corridor.door.isOpen = true
	return "дверь открыта"
}

type Street struct {
	baseLocation
	door *Door
}

func (street *Street) GetInfo() string {
	return "на улице весна. " + street.GetDestinationsInfo()
}

func (street *Street) isAvailable() (message string, isAvailable bool) {
	if !street.door.isOpen {
		return "дверь закрыта", false
	}
	return street.GetInfo(), true
}
