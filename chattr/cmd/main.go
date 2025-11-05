package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

func getChatFilePath(chatID int) string {
	return fmt.Sprintf("%vchat_%v", chatPath, chatID)
}

type chat struct {
	ID           int
	conversation string
}

func (c *chat) SetConversation(s string) {
	(*c).conversation = s
}

func (c chat) Conversation() string {
	return c.conversation
}

func (c chat) saveToFile() {
	os.WriteFile(getChatFilePath(c.ID), []byte(c.conversation), 0o666)
}

var (
	chats    map[int]chat = make(map[int]chat)
	wg                    = new(sync.WaitGroup)
	chatPath string
	scanner  *bufio.Scanner = bufio.NewScanner(os.Stdin)
)

func main() {
	if cwd, err := os.Getwd(); err == nil {
		chatPath = fmt.Sprintf("%schats/", cwd)
	} else {
		log.Fatalf("Current dir not found: %s", err)
	}

	loadChats()
	chatID := getChat()

	// redirect()

	chatLoop(chatID)
	wg.Wait()
}

func getChat() int {
	fmt.Println("Enter chat ID")
	scanner.Scan()
	userInput := scanner.Text()

	if cid, err := strconv.ParseInt(userInput, 0, 0); err != nil {
		return len(chats)
	} else {
		return int(cid)
	}
}

func loadChats() {
	os.MkdirAll(chatPath, 0o777)
	paths, err := os.ReadDir(chatPath)
	if err != nil {
		log.Fatalf("cannot list dir %s: %s", chatPath, err)
	}

	for _, j := range paths {
		chatContents, err := os.ReadFile(filepath.Join(chatPath, j.Name()))
		fmt.Println(j.Name(), string(chatContents))
		if err != nil {
			log.Fatalf("err reading file %s: %s", filepath.Join(chatPath, j.Name()), err)
		}
		// Assuming filename is chat_X, parse X
		var id int
		fmt.Sscanf(j.Name(), "chat_%d", &id)
		chats[id] = chat{id, string(chatContents)}
	}
}

func chatLoop(chatID int) {
	wg.Add(1)
	chats[chatID] = chat{chatID, ""}
	fmt.Println(chatID)
	fmt.Println(chats[chatID].Conversation())

chatloop:
	for {
		scanner.Scan()
		input := scanner.Text()
		if strings.Contains("Qq", input) {
			break chatloop
		}
		chats[chatID] = chat{chatID, fmt.Sprintf("%v \n %v", chats[chatID].Conversation(), input)}

	}

	chats[chatID].saveToFile()
	wg.Done()
}
