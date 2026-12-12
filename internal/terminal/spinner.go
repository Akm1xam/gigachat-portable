package terminal

import (
	"fmt"
	"time"
)

func StartSpinner(animate bool) func() {
	if !animate {
		fmt.Println("Генерация ответа...")
		return func() {}
	}

	frames := []string{
		"⠋", "⠙", "⠹", "⠸",
		"⠼", "⠴", "⠦", "⠧",
		"⠇", "⠏",
	}

	stop := make(chan struct{})
	done := make(chan struct{})

	fmt.Print(frames[0] + " Генерация ответа...")

	go func() {
		defer close(done)

		ticker := time.NewTicker(
			80 * time.Millisecond,
		)

		defer ticker.Stop()

		index := 0

		for {
			select {
			case <-stop:
				return

			case <-ticker.C:
				index = (index + 1) % len(frames)

				fmt.Printf(
					"\r%s Генерация ответа...",
					frames[index],
				)
			}
		}
	}()

	return func() {
		close(stop)
		<-done

		fmt.Print("\r\033[2K")
	}
}
