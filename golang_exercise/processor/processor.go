package processor

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

	"github.com/customerio/customerio_challenge/stream"
)

type AttrValue struct {
	Value     string
	Timestamp int64
}

type UserData struct {
	Attributes map[string]AttrValue 
	Events     map[string]int
}   

func ProcessInput(ctx context.Context, inFile string) map[string]*UserData {
	f, err := os.Open(inFile)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	ch, err := stream.Process(ctx, f)
	if err != nil {
		log.Fatal(err)
	}

	users := make(map[string]*UserData)
	visitedIDs := make(map[string]struct{}) 
	for rec := range ch {
		if ctx.Err() != nil {
			break
		}
		if rec.UserID == "" || rec.ID == "" {
			continue
		}

		if _, exists := visitedIDs[rec.ID]; exists {
			continue
		}
		visitedIDs[rec.ID] = struct{}{}

		u, ok := users[rec.UserID]
		if !ok {
			u = &UserData{
				Attributes: make(map[string]AttrValue),
				Events:     make(map[string]int),
			}
			users[rec.UserID] = u
		}

		switch rec.Type {
		case "attributes":
			handleAttributeUpdate(u, rec)
		case "event":
			handleEventCount(u, rec)
		}
	}

	if err := ctx.Err(); err != nil && err != context.Canceled {
		log.Fatal(err)
	}

	return users
}

func handleAttributeUpdate(u *UserData, rec *stream.Record) {
	for key, val := range rec.Data {
		current, exists := u.Attributes[key]
		if !exists || rec.Timestamp >= current.Timestamp {
			u.Attributes[key] = AttrValue{
				Value:     val,
				Timestamp: rec.Timestamp,
			}
		}
	}
}

func handleEventCount(u *UserData, rec *stream.Record) {
	if rec.Name == "" {
		return
	}
	u.Events[rec.Name]++
}

func WriteSummary(users map[string]*UserData, outFile string) {
	userIDs := make([]string, 0, len(users))
	for uid := range users {
		userIDs = append(userIDs, uid)
	}
	sort.Slice(userIDs, func(i, j int) bool {
		var ni, nj int
		_, errI := fmt.Sscanf(userIDs[i], "%d", &ni)
		_, errJ := fmt.Sscanf(userIDs[j], "%d", &nj)
		if errI == nil && errJ == nil {
			return ni < nj
		}
		return userIDs[i] < userIDs[j]
	})

	out, err := os.Create(outFile)
	if err != nil {
		log.Fatal(err)
	}
	defer out.Close()

	writer := bufio.NewWriter(out)
	for _, uid := range userIDs {
		u := users[uid]

		// Sorted attributes
		attrKeys := make([]string, 0, len(u.Attributes))
		for k := range u.Attributes {
			attrKeys = append(attrKeys, k)
		}
		sort.Strings(attrKeys)

		attrParts := make([]string, 0, len(attrKeys))
		for _, k := range attrKeys {
			attrParts = append(attrParts, fmt.Sprintf("%s=%s", k, u.Attributes[k].Value))
		}

		// Sorted events
		eventKeys := make([]string, 0, len(u.Events))
		for k := range u.Events {
			eventKeys = append(eventKeys, k)
		}
		sort.Strings(eventKeys)

		eventParts := make([]string, 0, len(eventKeys))
		for _, k := range eventKeys {
			eventParts = append(eventParts, fmt.Sprintf("%s=%d", k, u.Events[k]))
		}

		parts := append(attrParts, eventParts...)
		line := fmt.Sprintf("%s,%s", uid, strings.Join(parts, ","))
		writer.WriteString(line + "\n")
	}
	writer.Flush()
}
