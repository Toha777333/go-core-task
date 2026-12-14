package main

type StringIntMap struct {
	data map[string]int
}

func (m *StringIntMap) Add(key string, value int) {
	if m.data == nil {
		m.data = make(map[string]int)
	}
	m.data[key] = value
}

func (m *StringIntMap) Remove(key string) {
	if m.data == nil {
		return
	}
	delete(m.data, key)
}

func (m *StringIntMap) Copy() map[string]int {
	if m.data == nil {
		return make(map[string]int)
	}

	res := make(map[string]int, len(m.data))

	for k, v := range m.data {
		res[k] = v
	}
	return res
}

func (m *StringIntMap) Exist(key string) bool {
	if m.data == nil {
		return false
	}

	_, ok := m.data[key]
	return ok
}

func (m *StringIntMap) Get(key string) (int, bool) {
	if m.data == nil {
		return 0, false
	}

	v, ok := m.data[key]
	return v, ok
}
