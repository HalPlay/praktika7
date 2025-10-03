package main

import (
	"fmt"
	"time"
)

type CacheItem struct {
	value      interface{}
	expiration time.Time
}

type Cache struct {
	items map[string]CacheItem
}

func NewCache() *Cache {
	return &Cache{
		items: make(map[string]CacheItem),
	}
}

func (c *Cache) Set(key string, value interface{}, ttl time.Duration) {
	expiration := time.Now().Add(ttl)
	c.items[key] = CacheItem{
		value:      value,
		expiration: expiration,
	}
}

func (c *Cache) Get(key string) (interface{}, bool) {
	item, exists := c.items[key]
	if !exists {
		return nil, false
	}

	if time.Now().After(item.expiration) {
		delete(c.items, key)
		return nil, false
	}

	return item.value, true
}

func (c *Cache) Delete(key string) {
	delete(c.items, key)
}

func main() {
	cache := NewCache()

	cache.Set("имя", "Иван", 2*time.Second)
	cache.Set("возраст", 25, 5*time.Second)
	cache.Set("город", "Москва", 10*time.Second)

	if value, found := cache.Get("имя"); found {
		fmt.Println("имя:", value)
	}

	if value, found := cache.Get("возраст"); found {
		fmt.Println("возраст:", value)
	}

	time.Sleep(3 * time.Second)

	if value, found := cache.Get("имя"); found {
		fmt.Println("имя после ожидания:", value)
	} else {
		fmt.Println("имя истекло")
	}

	cache.Delete("город")

	if value, found := cache.Get("город"); found {
		fmt.Println("город после удаления:", value)
	} else {
		fmt.Println("город не найден")
	}
}
