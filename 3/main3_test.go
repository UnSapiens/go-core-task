package main

import (
	"maps"
	"testing"
)

func TestAdd(t *testing.T) {
	var got StringIntMap
	got.Add("tst", 1421)
	want := map[string]int{"tst": 1421}
	if !maps.Equal(got.data, want) {
		t.Errorf("несоответсвие мап требуется %v, получено %v\n", want, got)
	}
}

func TestRemove(t *testing.T) {
	var got StringIntMap
	got.Add("tst", 1421)
	if err := got.Remove("fff"); err == nil {
		t.Errorf("ошибка метода Remove не вызвалась обработка ошибки ошибочного ключа")
	}

	if err := got.Remove("tst"); err != nil {
		t.Errorf("ошибка метода Remove %v\n", err)
	}
	want := map[string]int{}
	if !maps.Equal(got.data, want) {
		t.Errorf("несоответствие мап требуется %v, получено %v\n", want, got)
	}
}

func TestCopy(t *testing.T) {
	buffMap := StringIntMap{
		data: map[string]int{"tst1": 1, "tst2": 2},
	}
	got := buffMap.Copy()
	want := map[string]int{"tst1": 1, "tst2": 2}
	if !maps.Equal(got, want) {
		t.Errorf("несоответствие мап требуется %v, получено %v\n", want, got)
	}
	got["tst1"] = 42
	if buffMap.data["tst1"] == 42 {
		t.Errorf("мапа не была скопирована")
	}
}

func TestExists(t *testing.T) {
	buffMap := StringIntMap{
		data: map[string]int{"tst1": 1, "tst2": 2},
	}
	got := buffMap.Exists("tst2")
	want := true
	if got != want {
		t.Errorf("ключ %q не найден в мапе, хотя ожидался\n", "tst2")
	}
	if got = buffMap.Exists("tst42"); got {
		t.Errorf("несуществующий ключ %q найден в мапе\n", "tst42")
	}
}

func TestGet(t *testing.T) {
	buffMap := StringIntMap{
		data: map[string]int{"tst1": 1, "tst2": 2},
	}
	type res struct {
		val int
		ok  bool
	}
	var got res
	got.val, got.ok = buffMap.Get("tst1")
	want := res{val: 1, ok: true}

	if got != want {
		t.Errorf("несоответствие полученного значения получено %v, необходимо %v\n", got, want)
	}

	if got.val, got.ok = buffMap.Get("tst42"); got.ok {
		t.Errorf("несуществующий ключ %q найден в мапе\n", "tst42")
	}
}
