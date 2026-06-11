package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

var fileFlag = flag.String("file", "", "path to a compiled asm binary")

var MOV_FIELD = []string{
	"al", "cl", "dl", "bl", "ah", "ch", "dh", "bh",
	"ax", "cx", "dx", "bx", "sp", "bp", "si", "di",
}

func main() {
	flag.Parse()
	data, err := os.ReadFile(*fileFlag)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("bits 16\n\n")

	for i := 0; i < len(data); i += 1 {
		point := data[i]

		instruction := point >> 2
		switch instruction {
		case 34: // MOV
			{
				d := point&2 == 1
				w := point&1 == 1

				i += 1
				point = data[i]

				mod := point >> 6
				reg := (point >> 3) & 7
				rmm := point & 7

				if mod != 3 {
					log.Fatalf("Unknown MOV mode: %b", mod)
				}

				var dstField byte
				var srcField byte
				if d {
					dstField = reg
					srcField = rmm
				} else {
					dstField = rmm
					srcField = reg
				}

				if w {
					srcField += 8
					dstField += 8
				}

				dst := MOV_FIELD[dstField]
				src := MOV_FIELD[srcField]

				fmt.Printf("mov %s, %s\n", dst, src)
			}
		default:
			{
				log.Fatalf("Unknown instruction: %b", instruction)
			}
		}
	}
}
