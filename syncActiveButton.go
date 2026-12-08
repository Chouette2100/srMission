package main

import (
    "fmt"
    "log"
    "strings"
    "time"
    "github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)
func SyncActiveButton(page *rod.Page, targetText []string) error {
    // 1. 対象となるボタン群をすべて取得
    buttons := page.MustElements(".st-activate__button")

    nhit := 0
    for _, btn := range buttons {
        sleep(0.4)
        text := btn.MustText()
        isTarget := false
        for _, t := range targetText {
            // if strings.Contains(text, t) {
            if text == t {
                isTarget = true
                nhit++
                break
            }
        }
        hasClassActive := strings.Contains(*btn.MustAttribute("class"), "active")

        if isTarget {
            // ターゲットなら、activeでなければクリック
            if !hasClassActive {
                // btn.MustClick()
                err := doClick(btn)
                if err != nil {
                    err = fmt.Errorf("failed to click target button %q: %v", text, err)
                    log.Printf("ERROR: %s", err.Error())
                    continue
                }
            }
        } else {
            // ターゲット以外なら、activeならクリック（解除）
            if hasClassActive {
                // btn.MustClick()
                err := doClick(btn)
                if err != nil {
                    err = fmt.Errorf("failed to click non-target button %w", err)
                    log.Printf("ERROR: %s", err.Error())
                    continue
                }
            }
        }
    }
    ndlg := len(targetText)
    if nhit != ndlg {
        return fmt.Errorf("expected %d target buttons, but found %d", ndlg, nhit)
    }
    return nil
}
func doClick(btn *rod.Element) error {
    if _, err := btn.Timeout(10 * time.Second).WaitInteractable(); err != nil {
        return fmt.Errorf("button %q is not interactable: %v", btn.MustText(), err)
    }
    if err := btn.Timeout(10 * time.Second).Click(proto.InputMouseButtonLeft, 1); err != nil {
        return fmt.Errorf("failed to click button %q: %v", btn.MustText(), err)
    }
    return nil
}