package main

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"

	tgbotapi "github.com/skinass/telegram-bot-api/v5"
)

var (
	// BotToken @BotFather в телеграме даст вам токен. Если захотите потыкать своего бота через телегу - используйте именно его
	BotToken = ""

	// WebhookURL Урл, в который будет стучаться телега при получении сообщения от пользователя.
	// Может быть как айпишником личной виртуалки, так и просто выдан сервисом для деплоя
	WebhookURL = "https://48473fdb745264c3-45-85-105-211.serveousercontent.com"

	tasksById = make(map[int64]Task)
	increment int
)

func getTasks(chatUserName string) string {
	var str strings.Builder
	for _, task := range tasksById {
		str.WriteString(fmt.Sprintf("%d. %s by @%s\n", task.index, task.text, task.createByUsername.username))
		switch task.assignedUser.username {
		case chatUserName:
			str.WriteString("assignee: я\n")
			str.WriteString(fmt.Sprintf("/unassign_%d /resolve_%d\n\n", task.index, task.index))
		case "":
			str.WriteString(fmt.Sprintf("/assign_%d\n\n", task.index))
		default:
			str.WriteString(fmt.Sprintf("assignee: @%s", task.assignedUser.username))
		}
	}
	return strings.Trim(str.String(), "\n")
}

type Task struct {
	index            int
	createByUsername TaskUser
	text             string
	assignedUser     TaskUser
}

func (task *Task) ordered() {

}

type TaskUser struct {
	chatId   int64
	username string
}

func startTaskBot(ctx context.Context) error {
	bot, err := tgbotapi.NewBotAPI(BotToken)
	if err != nil {
		log.Fatalf("NewBotAPI failed: %s", err)
	}

	bot.Debug = true

	log.Printf("Authorized on account %s", bot.Self.UserName)
	wh, err := tgbotapi.NewWebhook(WebhookURL)
	if err != nil {
		log.Fatalf("NewWebhook failed: %s", err)
	}

	_, err = bot.Request(wh)
	if err != nil {
		log.Fatalf("SetWebhook failed: %s", err)
	}

	updates := bot.ListenForWebhook("/")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	go func() {
		log.Fatalln("http err:", http.ListenAndServe(":"+port, nil))
	}()
	fmt.Println("start listen :" + port)

	for update := range updates {
		text := strings.Split(update.Message.Text, " ")
		args := strings.Split(text[0], "_")
		chat := update.Message.Chat

		var msg tgbotapi.MessageConfig

		switch args[0] {

		case "/tasks":
			if len(tasksById) == 0 {
				msg = tgbotapi.NewMessage(chat.ID, "Нет задач")
			} else {
				msg = tgbotapi.NewMessage(chat.ID, getTasks(chat.UserName))
			}
			_, err := bot.Send(msg)
			if err != nil {
				log.Fatalf("/tasks failed send response: %s", err)
			}

		case "/new":
			taskText := strings.Join(text[1:], " ")
			increment++
			task := Task{
				index:            increment,
				createByUsername: TaskUser{chat.ID, chat.UserName},
				text:             taskText,
			}
			tasksById[int64(task.index)] = task
			msg = tgbotapi.NewMessage(
				chat.ID,
				fmt.Sprintf("Задача \"%s\" создана, id=%d", task.text, task.index),
			)
			_, err := bot.Send(msg)
			if err != nil {
				log.Fatalf("/new failed send response: %s", err)
			}

		case "/assign":
			taskId, _ := strconv.Atoi(args[1])
			if val, ok := tasksById[int64(taskId)]; ok {
				var notifyChatId = val.assignedUser.chatId
				val.assignedUser = TaskUser{
					chat.ID,
					chat.UserName,
				}
				tasksById[int64(taskId)] = val

				msg = tgbotapi.NewMessage(
					chat.ID,
					fmt.Sprintf("Задача \"%s\" назначена на вас", val.text),
				)
				bot.Send(msg)

				if notifyChatId == 0 {
					notifyChatId = val.createByUsername.chatId
				}

				if notifyChatId != chat.ID {
					msg = tgbotapi.NewMessage(
						notifyChatId,
						fmt.Sprintf("Задача \"%s\" назначена на @%s", val.text, val.assignedUser.username),
					)
					bot.Send(msg)
				}
			}

		case "/unassign":
			taskId, _ := strconv.Atoi(args[1])
			if val, ok := tasksById[int64(taskId)]; ok {
				if val.assignedUser.username == chat.UserName {
					val.assignedUser = TaskUser{}
					tasksById[int64(taskId)] = val

					msg = tgbotapi.NewMessage(
						chat.ID,
						fmt.Sprint("Принято"),
					)
					bot.Send(msg)

					msg = tgbotapi.NewMessage(
						val.createByUsername.chatId,
						fmt.Sprintf("Задача \"%s\" осталась без исполнителя", val.text),
					)
					bot.Send(msg)
				} else {
					msg = tgbotapi.NewMessage(
						chat.ID,
						fmt.Sprint("Задача не на вас"),
					)
					bot.Send(msg)
				}
			}
		case "/resolve":
			taskId, _ := strconv.Atoi(args[1])
			if task, ok := tasksById[int64(taskId)]; ok {
				delete(tasksById, int64(taskId))

				msg = tgbotapi.NewMessage(
					task.assignedUser.chatId,
					fmt.Sprintf("Задача \"%s\" выполнена", task.text),
				)
				bot.Send(msg)

				msg = tgbotapi.NewMessage(
					task.createByUsername.chatId,
					fmt.Sprintf("Задача \"%s\" выполнена @%s", task.text, task.assignedUser.username),
				)
				bot.Send(msg)
			}
		case "/my":
			msg = tgbotapi.NewMessage(chat.ID, getMyTasks(chat.ID))
			bot.Send(msg)
		case "/owner":
			msg = tgbotapi.NewMessage(chat.ID, getOwnerTasks(chat.ID))
			bot.Send(msg)
		default:
			msg = tgbotapi.NewMessage(chat.ID, `Команды бота

/new Написать тесты — создать задачу
/tasks — показать все задачи
/my — показать задачи, назначенные на тебя
/owner — показать задачи, которые ты создал

/assign_1 — взять задачу №1 на себя
/unassign_1 — снять с себя задачу №1
/resolve_1 — завершить задачу №1

Замени 1 на ID нужной задачи из /tasks.`)
			bot.Send(msg)
		}
	}
	return nil
}

func getMyTasks(userId int64) string {
	var str strings.Builder

	var myTasks []Task
	for _, task := range tasksById {
		if task.assignedUser.chatId == userId {
			myTasks = append(myTasks, task)
		}
	}
	slices.SortFunc(myTasks, func(a, b Task) int {
		return cmp.Compare(a.index, b.index)
	})

	for _, task := range myTasks {
		str.WriteString(fmt.Sprintf("%d. %s by @%s\n", task.index, task.text, task.createByUsername.username))
		str.WriteString(fmt.Sprintf("/unassign_%d /resolve_%d\n\n", task.index, task.index))
	}

	return strings.Trim(str.String(), "\n")
}

func getOwnerTasks(userId int64) string {
	var ownerTasks []Task
	for _, task := range tasksById {
		if task.createByUsername.chatId == userId {
			ownerTasks = append(ownerTasks, task)
		}
	}
	if len(ownerTasks) == 0 {
		return "Нет задач"
	}

	slices.SortFunc(ownerTasks, func(a, b Task) int {
		return cmp.Compare(a.index, b.index)
	})

	var str strings.Builder
	for _, task := range ownerTasks {
		fmt.Fprintf(&str, "%d. %s by @%s\n", task.index, task.text, task.createByUsername.username)
		switch task.assignedUser.chatId {
		case 0:
			fmt.Fprintf(&str, "/assign_%d\n", task.index)
		case userId:
			fmt.Fprintf(&str, "/unassign_%d /resolve_%d\n", task.index, task.index)
		}
		str.WriteByte('\n')
	}
	return strings.TrimRight(str.String(), "\n")
}

func main() {
	err := startTaskBot(context.Background())
	if err != nil {
		panic(err)
	}
}
