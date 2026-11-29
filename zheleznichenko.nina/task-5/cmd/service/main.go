package main

import (
	"context"
	"fmt"
	"time"

	"zheleznichenko.nina/task-5/pkg/conveyer"
	"zheleznichenko.nina/task-5/pkg/handlers"
)

func main() {
	conv := conveyer.New(10)

	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "dec")
	conv.RegisterSeparator(handlers.SeparatorFunc, "dec", []string{"out1", "out2"})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		_ = conv.Send("in", "hello")
		_ = conv.Send("in", "world")
		time.Sleep(200 * time.Millisecond)
		cancel()
	}()

	_ = conv.Run(ctx)

	v1, _ := conv.Recv("out1")
	v2, _ := conv.Recv("out2")
	v3, _ := conv.Recv("out1")

	fmt.Println("out1:", v1)
	fmt.Println("out2:", v2)
	fmt.Println("out1 after close:", v3)
}
