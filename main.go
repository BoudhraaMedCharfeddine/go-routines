package main

import (
	"fmt"
	"sync"
	"time"
)

// Fonction qui simule un travailleur (worker) recevant des tâches via un canal
func worker(id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		fmt.Printf("Worker %d traite la tâche %d\n", id, job)
		time.Sleep(time.Second) // Simule un travail
		results <- job * 2      // Résultat : double de la tâche
	}
}

func main() {
	const numJobs = 5
	const numWorkers = 3

	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	var wg sync.WaitGroup

	// Lancer les workers
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go worker(w, jobs, results, &wg)
	}

	// Envoyer les tâches
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs)

	// Attendre que tous les workers terminent
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collecter les résultats
	for result := range results {
		fmt.Printf("Résultat : %d\n", result)
	}

	fmt.Println("Tous les travaux sont terminés.")
}