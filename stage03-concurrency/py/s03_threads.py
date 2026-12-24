"""threading + queue.Queue 生产者消费者，对照 Go 的 worker pool。"""

import queue
import threading


def worker(tasks: queue.Queue[int | None], results: list[int], lock: threading.Lock) -> None:
    while True:
        item = tasks.get()
        try:
            if item is None:
                return
            with lock:
                results.append(item * item)
        finally:
            tasks.task_done()


def run(tasks_count: int = 20, worker_count: int = 3) -> list[int]:
    tasks: queue.Queue[int | None] = queue.Queue()
    results: list[int] = []
    lock = threading.Lock()
    threads = [
        threading.Thread(target=worker, args=(tasks, results, lock), daemon=True)
        for _ in range(worker_count)
    ]
    for t in threads:
        t.start()
    for i in range(tasks_count):
        tasks.put(i + 1)
    for _ in threads:
        tasks.put(None)
    tasks.join()
    for t in threads:
        t.join()
    return sorted(results)


if __name__ == "__main__":
    print(run())
