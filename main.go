package main

import (
	"flag"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type Queue struct {
	mu      sync.Mutex
	msgs    []string
	waiters []chan string
}

var (
	queues = make(map[string]*Queue)
	qmu    sync.RWMutex
)

func getQueue(name string) *Queue {
	qmu.RLock()
	q, ok := queues[name]
	qmu.RUnlock()
	if ok {
		return q
	}
	qmu.Lock()
	defer qmu.Unlock()
	if q, ok = queues[name]; ok {
		return q
	}
	q = &Queue{}
	queues[name] = q
	return q
}

// removeWaiter хелпер для безопасного удаления канала ожидания
func (q *Queue) removeWaiter(target chan string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i, ch := range q.waiters {
		if ch == target {
			q.waiters = append(q.waiters[:i], q.waiters[i+1:]...)
			break
		}
	}
}

func handler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Path[1:]
	if name == "" {
		http.Error(w, "", http.StatusBadRequest)
		return
	}
	q := getQueue(name)

	if r.Method == http.MethodPut {
		v := r.URL.Query().Get("v")
		if v == "" {
			http.Error(w, "", http.StatusBadRequest)
			return
		}
		q.mu.Lock()
		if len(q.waiters) > 0 {
			wch := q.waiters[0]
			q.waiters = q.waiters[1:]
			q.mu.Unlock()
			select {
			case wch <- v:
			default:
			}
		} else {
			q.msgs = append(q.msgs, v)
			q.mu.Unlock()
		}
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method == http.MethodGet {
		timeout := 0
		if t := r.URL.Query().Get("timeout"); t != "" {
			var err error
			timeout, err = strconv.Atoi(t)
			if err != nil {
				http.Error(w, "", http.StatusBadRequest)
				return
			}
		}

		result := make(chan string, 1)

		q.mu.Lock()
		if len(q.msgs) > 0 {
			msg := q.msgs[0]
			q.msgs = q.msgs[1:]
			// Помогаем GC: если очередь опустела, сбрасываем капасити старого массива
			if len(q.msgs) == 0 {
				q.msgs = nil
			}
			q.mu.Unlock()
			w.Write([]byte(msg))
			return
		}

		if timeout == 0 {
			q.mu.Unlock()
			http.Error(w, "", http.StatusNotFound)
			return
		}

		q.waiters = append(q.waiters, result)
		q.mu.Unlock()

		select {
		case msg := <-result:
			w.Write([]byte(msg))
		case <-r.Context().Done(): // Спасаемся от зомби-горутин при обрыве соединения
			q.removeWaiter(result)
		case <-time.After(time.Duration(timeout) * time.Second):
			q.removeWaiter(result)
			// Финальная проверка: вдруг сообщение успело залететь во время таймаута
			select {
			case msg := <-result:
				w.Write([]byte(msg))
			default:
				http.Error(w, "", http.StatusNotFound)
			}
		}
		return
	}
	http.Error(w, "", http.StatusMethodNotAllowed)
}

func main() {
	port := flag.Int("p", 8080, "service port")
	flag.Parse()
	http.HandleFunc("/", handler)
	http.ListenAndServe(fmt.Sprintf(":%d", *port), nil)
}
