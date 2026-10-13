package main

import (
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

type Gift struct {
	Name  string
	Count int
}

// buildGiftThrowOrderForTurns returns the order to throw gifts for a fixed
// number of turns. Each returned entry stores the stock immediately before the
// 10-unit throw, so the caller can use Name as the gift ID and Count as the
// pre-throw quantity.
func buildGiftThrowOrderForTurns(giftlist []Gift, turns int) []Gift {
	if len(giftlist) == 0 || turns <= 0 {
		return nil
	}

	work := make([]Gift, len(giftlist))
	copy(work, giftlist)

	plan := make([]Gift, 0, turns)
	for len(plan) < turns {
		bestIndex := -1
		bestCount := -1
		for i, gift := range work {
			if gift.Count < 10 {
				continue
			}
			if gift.Count > bestCount {
				bestIndex = i
				bestCount = gift.Count
			}
		}
		if bestIndex < 0 {
			break
		}

		current := work[bestIndex]
		plan = append(plan, Gift{Name: current.Name, Count: current.Count})
		work[bestIndex].Count -= 10
	}

	return plan
}

func buildGiftThrowOrder(giftlist []Gift) []Gift {
	return buildGiftThrowOrderForTurns(giftlist, 10)
}

func buildGiftExtractionPlan(giftlist []Gift) []Gift {
	return buildGiftThrowOrderForTurns(giftlist, 10)
}

func giftThrowBatchSizes(total int) []string {
	if total <= 0 {
		return nil
	}
	if total == 1 {
		return []string{"1"}
	}
	if total%10 != 0 || total > 100 {
		return nil
	}

	batches := make([]string, 0, total/10)
	for i := 0; i < total/10; i++ {
		batches = append(batches, "10")
	}
	return batches
}

func throwGiftByOrder(page *rod.Page, order []Gift, total int) error {
	if len(order) == 0 {
		return fmt.Errorf("gift order is empty")
	}
	if total <= 0 {
		return nil
	}

	batches := giftThrowBatchSizes(total)
	if len(batches) == 0 {
		return fmt.Errorf("unsupported gift quantity: %d", total)
	}

	for i, batch := range batches {
		giftID := order[i%len(order)].Name
		if err := throwGift(page, giftID, batch); err != nil {
			return err
		}
	}
	return nil
}

func checkGiftInventory(page *rod.Page) (giftlist []Gift, err error) {
	giftlist = []Gift{
		{Name: "3000669", Count: 0},
		{Name: "3000670", Count: 0},
		{Name: "3000671", Count: 0},
		{Name: "3000672", Count: 0},
		{Name: "3000673", Count: 0},
		{Name: "3000841", Count: 0},
		{Name: "3000842", Count: 0},
		{Name: "3000843", Count: 0},
		{Name: "3000844", Count: 0},
		{Name: "3000845", Count: 0},
	}
	//  .st-gift_box div[gift_id="3000670"] .button
	// .st-gift_box div[gift_id="3000670"] .num      text "x 120"

	for i, gift := range giftlist {
		selector := fmt.Sprintf(".st-gift_box div[gift_id=\"%s\"] .num", gift.Name)
		elem, err := page.Timeout(10 * time.Second).Element(selector)
		if err != nil {
			return nil, fmt.Errorf("failed to find element for gift %s: %w", gift.Name, err)
		}
		text, err := elem.Text()
		if err != nil {
			log.Printf("Error: failed to get text for gift %s: %v\n", gift.Name, err)
		}
		// text is expected to be in the format "x 120"
		var count int
		texta := strings.Split(text, " ")
		if len(texta) != 2 {

			log.Printf("Error: unexpected text format for gift %s: %s\n", gift.Name, text)
			continue
		} else {
			count, err = strconv.Atoi(texta[1])
			if err != nil {
				log.Printf("Error: failed to parse count for gift %s: %v\n", gift.Name, err)
			}
			giftlist[i].Count = count
		}
	}

	// ここではブラウザの在庫読み取り結果そのものを返す。
	// どの順番で投げるかは別の純粋関数 buildGiftThrowOrderForTurns() で決める。
	sort.Slice(giftlist, func(i, j int) bool {
		return giftlist[i].Count > giftlist[j].Count
	})

	for _, gift := range giftlist {
		log.Printf("Inventory: Gift ID: %s, Count: %d\n", gift.Name, gift.Count)
	}

	return giftlist, nil
}

// 指定したセットのギフトを投げる
func throwGift(page *rod.Page, giftID string, count string) error {

	var err error

	selector := ""
	selectorX := ""

	switch giftID {
	case "3000669", "3000670", "3000671", "3000672", "3000673",
		"3000841", "3000842", "3000843", "3000844", "3000845":
		// StarsAndSeeds
		selector = fmt.Sprintf("li.gift div[gift_id=\"%s\"] button", giftID)
	case "3001564", "3001567":
		// 文字ギフト
		for i := 0; i < 4; i++ {
			findElementAndClick(page, ".st-gift_box .slider-next", 0.3, 0.0)
		}
		sleep(0.5)
		selectorX = fmt.Sprintf("//div[contains(@class,'st-gift_box')]//img[contains(@src,'%s')]/..", giftID)
	default:
		return fmt.Errorf("invalid gift ID: %s", giftID)
	}
	log.Printf("throwGift: clicking gift button for gift %s\n", selector)

	sleep(1)
	err = page.WaitIdle(10 * time.Second)
	if err != nil {
		return fmt.Errorf("failed to wait for page idle: %w", err)
	}

	var gbtn *rod.Element
	if selectorX != "" {
		gbtn, err = page.Timeout(20 * time.Second).ElementX(selectorX)
	} else {
		gbtn, err = page.Timeout(20 * time.Second).Element(selector)
	}
	if err != nil {
		return fmt.Errorf("failed to find element for gift %s: %w", giftID, err)
	}
	if _, err = gbtn.WaitInteractable(); err != nil {
		return fmt.Errorf("button not interactable for gift %s: %w", giftID, err)
	}
	if err = gbtn.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return fmt.Errorf("failed to click button for gift %s: %w", giftID, err)
	}

	switch count {
	case "10":
		selector = ".st-gift_quantity_selector__list li:last-child .st-gift_quantity_selector__button"
	case "1":
		selector = "li.st-gift_quantity_selector__item:nth-child(1) > button:nth-child(1)"
	default:
		return fmt.Errorf("invalid count: %s", count)
	}

	btn, err := page.Timeout(10 * time.Second).Element(selector)
	if err != nil {
		return fmt.Errorf("failed to find element for gift %s with count %s: %w", giftID, count, err)
	}
	if _, err = btn.WaitInteractable(); err != nil {
		return fmt.Errorf("button not interactable for gift %s with count %s: %w", giftID, count, err)
	}
	if err := btn.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return fmt.Errorf("failed to click button for gift %s with count %s: %w", giftID, count, err)
	}

	// まとめて投げていいか？があれば確認する。
	sleep(0.5)
	cfm, err := page.Timeout(5 * time.Second).Element(".st-bulk_gift_confirm_modal__submit")
	if err != nil {
		return fmt.Errorf("confirm button not found %s: %w", giftID, err)
	}
	if _, err = cfm.WaitInteractable(); err != nil {
		return fmt.Errorf("confirm button not interactable for gift %s: %w", giftID, err)
	}
	if err := cfm.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return fmt.Errorf("failed to click confirm button for gift %s: %w", giftID, err)
	}
	sleep(0.5)
	return nil
}
