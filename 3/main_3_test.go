package main

import "testing"

func TestAdd(t *testing.T) {
	m := &StringIntMap{}
	m.Add("one", 1)
	v, ok := m.data["one"]

	if !ok {
		t.Fatalf("Key not found")
	}

	if v != 1 {
		t.Errorf("Expected %v, got %v", 1, v)
	}
}

func TestRemove(t *testing.T) {
	m := &StringIntMap{}
	m.Add("one", 1)
	m.Add("two", 2)

	m.Remove("one")

	_, ok := m.data["one"]
	if ok {
		t.Errorf("Удаленный ключ продолжил существовать")
	}

	v, ok := m.data["two"]
	if !ok {
		t.Errorf("Ключ который не удаляли исчез")
	}

	if v != 2 {
		t.Errorf("Значение не удаленного ключа ожидалось %v, оказалось %v", 2, v)
	}
}

func TestCopy(t *testing.T) {
	m := &StringIntMap{}
	m.Add("one", 1)
	m.Add("two", 2)

	mCopy := m.Copy()
	if len(mCopy) != 2 {
		t.Errorf("В копии ожидалось 2 элемента, получили %v", len(mCopy))
	}

	if mCopy["one"] != 1 || mCopy["two"] != 2 {
		t.Errorf("В копии ожидалось значения one=1 two=2, получили %v", mCopy)
	}

	m.data["one"] = 10
	if mCopy["one"] != 1 {
		t.Errorf("В копии ожидалось значения one=1, получили %v", mCopy["one"])
	}
}

func TestExist(t *testing.T) {
	m := &StringIntMap{}
	m.Add("one", 1)
	m.Add("two", 2)

	if !m.Exist("one") {
		t.Errorf("Ожидалось что элемент one есть%v", m)
	}

	if !m.Exist("two") {
		t.Errorf("Ожидалось что элемент two есть%v", m)
	}

	if m.Exist("three") {
		t.Errorf("Ожидалось что элемент three не существует%v", m)
	}
}

func TestGet(t *testing.T) {
	m := &StringIntMap{}
	m.Add("one", 1)
	m.Add("two", 2)

	v, ok := m.Get("one")

	if !ok {
		t.Errorf("Ожидалось что ключ one существует")
	}

	if v != 1 {
		t.Errorf("Значение ключа ожидалось %v, оказалось %v", 1, v)
	}

	_, ok = m.Get("three")

	if ok {
		t.Errorf("Ожидалось что ключ three отсуствует")
	}
}
