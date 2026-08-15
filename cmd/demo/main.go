package main

import (
	"context"
	"fmt"
	"time"
	"example.com/go62/row"
	"example.com/go62/pager"
)

func main() {
	v := row.PageRow{ID:"demo", State:"new", UpdatedAt:time.Now()}
	err := pager.Process(context.Background(), []row.PageRow{v}, func(got row.PageRow) error { fmt.Println(got.ID); return nil })
	if err != nil { panic(err) }
}
