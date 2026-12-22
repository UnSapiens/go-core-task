package main

import (
	"errors"
	"fmt"
	"maps"
	"strconv"
)

type StringIntMap struct {
	data map[string]int
}

func (m *StringIntMap) Add(key string, value int) {
	if m.data == nil {
		m.data = make(map[string]int)
	}
	m.data[key] = value
}

func (m *StringIntMap) Remove(key string) error {
	if m.data == nil {
		return errors.New("map is empty")
	}

	if !m.Exists(key) {
		return errors.New("key not found")
	}
	delete(m.data, key)
	return nil
}

func (m *StringIntMap) Copy() map[string]int {
	if m.data != nil {
		return maps.Clone(m.data)
	} else {
		return make(map[string]int)
	}
}

func (m *StringIntMap) Exists(key string) bool {
	_, ok := m.data[key]
	return ok
}

func (m *StringIntMap) Get(key string) (int, bool) {
	val, ok := m.data[key]
	return val, ok
}

func main() {
	var instanceMap StringIntMap
	for i := 0; i < 10; i++ {
		instanceMap.Add("el"+strconv.Itoa(i), i)
	}

	fmt.Printf("копированная мапа - %v\n", instanceMap.Copy())
	fmt.Printf("наличие 'el4' - %v; наличие 'el34' - %v\n",
		instanceMap.Exists("el4"), instanceMap.Exists("el34"))

	val, _ := instanceMap.Get("el4")
	fmt.Printf("элемент мапы - %v\n", val)

	fmt.Printf("Мапа до удаления - %v\n", instanceMap)
	instanceMap.Remove("el4")
	fmt.Printf("Мапа после удаления - %v\n", instanceMap)
}
