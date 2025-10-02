package main

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"unicode"
)

type Message struct {
	Sender *Player
	Text   string
}

type Player struct {
	name string
	st_name string
	chat chan string
	pmap *Map
}

type Map struct {
	id       int
	players  map[string]*Player
	messages chan Message
	mu       sync.RWMutex
}

type Game struct {
	maps    map[int]*Map
	players map[string]*Player
	mu sync.RWMutex
}

func NewGame(mapIds []int) (*Game, error) {
	maps := make(map[int]*Map)
	for _, id := range mapIds {
		if id <= 0 {
			return nil, errors.New("map id cannot be zero or negative")
		}
		maps[id] = &Map{
			id:       id,
			players:  make(map[string]*Player),
			messages: make(chan Message, 100),
		}
	}

	game := &Game{
		maps:    maps,
		players: make(map[string]*Player),
	}

	for _, m := range game.maps {
		go m.FanOutMessages()
	}

	return game, nil
}

func (g *Game) ConnectPlayer(name string) error {
	g.mu.Lock()
  defer g.mu.Unlock()
	_, ok := g.players[strings.ToLower(name)]
	if ok {
		return errors.New("player already exists")
	}
	name_key := strings.ToLower(name)
	st_name := string(unicode.ToUpper(rune(name_key[0]))) + name_key[1:]
	g.players[name_key] = &Player{
		name: name,
		st_name: st_name,
		chat: make(chan string, 100),
	}
	return nil
}

func (g *Game) SwitchPlayerMap(name string, mapId int) error {
	gmap, ok1 := g.maps[mapId]
	g.mu.RLock()
	player, ok2 := g.players[strings.ToLower(name)]
	g.mu.RUnlock()
	if !ok1 || !ok2 {
		return errors.New("not possible")
	}

	gmap.mu.Lock()
  defer gmap.mu.Unlock()
	_, exists := gmap.players[strings.ToLower(name)]
	if exists {
		return errors.New("player already in the map")
	}
	gmap.players[strings.ToLower(name)] = player
	player.pmap = gmap
	return nil
}

func (g *Game) GetPlayer(name string) (*Player, error) {
	g.mu.RLock()
  defer g.mu.RUnlock()
	player, ok := g.players[strings.ToLower(name)]
	if !ok {
		return nil, errors.New("player does not exist")
	}
	return player, nil
}

func (g *Game) GetMap(mapId int) (*Map, error) {
	if mapId <= 0 {
		return nil, errors.New("map id can not be negative")
	}
	gmap, ok := g.maps[mapId]
	if !ok {
		return nil, errors.New("map does not exist")
	}
	return gmap, nil
}

func (m *Map) FanOutMessages() {
	for msg := range m.messages {
		text := fmt.Sprintf("%s says: %s", msg.Sender.st_name, msg.Text)
		for _, player := range m.players {
			if player.st_name == msg.Sender.st_name {
				continue
			}
			select {
			case player.chat <- text:
				// Message sent successfully
			default:
				// Handle channel full error (e.g., log or skip)
				fmt.Printf("Player %s chat channel full, message dropped\n", player.name)
			}
		}
	}
}

func (p *Player) GetChannel() <-chan string {
	return p.chat
}

func (p *Player) SendMessage(msg string) error {
	if p.pmap == nil {
		return errors.New("player not in any map")
	}
	p.pmap.messages <- Message{Sender: p, Text: msg}
	return nil
}

func (p *Player) GetName() string {
	return p.name
}