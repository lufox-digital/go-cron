// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human_test

import (
	"fmt"
	"time"

	cron "github.com/netresearch/go-cron"
	"github.com/netresearch/go-cron/human"
)

func ExampleNew() {
	c := cron.New(cron.WithParser(human.New(cron.FullParser())), cron.WithLocation(time.UTC))

	id, err := c.AddFunc("@lang-en weekdays at 6pm", func() { fmt.Println("Going home") })
	if err != nil {
		fmt.Println(err)
		return
	}
	friday := time.Date(2027, 1, 1, 20, 0, 0, 0, time.UTC)
	fmt.Println(c.Entry(id).Schedule.Next(friday).Format(time.RFC1123))
	// Output: Mon, 04 Jan 2027 18:00:00 UTC
}

func ExampleParser_Spec() {
	p := human.New(cron.FullParser())
	for _, text := range []string{
		"@lang-en every 5 minutes", "@lang-en weekdays at 6pm", "@lang-en at 9 am every day New York time",
		"@lang-en every 7 minutes", "0 9 * * MON-FRI",
	} {
		spec, err := p.Spec(text)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Println(spec)
	}
	// Output:
	// */5 * * * *
	// 0 18 * * 1-5
	// CRON_TZ=America/New_York 0 9 * * *
	// "@lang-en every 7 minutes": "every 7 minutes" does not come out even in an hour, write "every 7 minutes, starting over each hour", "every 7 minutes from Unix epoch" or "every 7 minutes from when scheduling started"
	// 0 9 * * MON-FRI
}
