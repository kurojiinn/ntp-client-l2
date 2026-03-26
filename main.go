package main

import (
	"fmt"
	"os"
	"time"

	"github.com/beevik/ntp"
)

const ntpServer = "pool.ntp.org"

func main() {
	t, err := ntp.Time(ntpServer)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ошибка при получении времени %v", err)

		os.Exit(1)
	}
	fmt.Printf("Время в NTP %s", t.Format(time.RFC3339))
}
