package main

import (
	"fmt"
	"sort"
	"strings"
)

type Data struct {
	MapKey string
	Length int
}

func main() {
	data := []string{"пятак", "пятак", "пятка", "тяпка", "листок", "слиток", "столик", "стол"}
	result := make(map[string][]string)

	for i, w := range data {
		data[i] = strings.ToLower(w)
		v := []rune(data[i])
		sort.Slice(v, func(i, j int) bool {
			return v[i] < v[j]
		})
		if _, ok := result[string(v)]; !ok {
			result[string(v)] = []string{data[i]}
		} else {
			result[string(v)] = append(result[string(v)], data[i])
		}
	}

	replica := make([]Data, 0, len(result))

	for _, v := range result {
		result[v[0]] = v
	}
	for k, v := range result {
		if v[0] != k || len(v) == 1 {
			delete(result, k)
		}
	}
	for k, v := range result {
		replica = append(replica, Data{
			MapKey: k,
			Length: len(v),
		})
	}

	sort.Slice(replica, func(i, j int) bool {
		return replica[i].Length > replica[j].Length
	})

	for _, v := range replica {
		fmt.Printf("%s: %v\n", v.MapKey, result[v.MapKey])
	}
}
