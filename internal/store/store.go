package store

import (
	"iter"
	"sync"
	"time"
)

// ComplianceReport represents a single compliance check result
type ComplianceReport struct {
	RepoName      string
	PRNumber      int
	Author        string
	Score         int
	MaxScore      int
	Breakdown     map[string]bool // key: check name, value: passed
	Timestamp     time.Time
	CheckDetails  map[string]int // key: check name, value: points awarded
}

// Store represents a thread-safe in-memory store for compliance reports
type Store struct {
	mu       sync.RWMutex
	reports  []ComplianceReport
}

// NewStore creates a new thread-safe store
func NewStore() *Store {
	return &Store{
		reports: make([]ComplianceReport, 0),
	}
}

// Add adds a new compliance report to the store
func (s *Store) Add(report ComplianceReport) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	// Set timestamp if not already set
	if report.Timestamp.IsZero() {
		report.Timestamp = time.Now()
	}
	
	s.reports = append(s.reports, report)
}

// GetAll returns all compliance reports
func (s *Store) GetAll() []ComplianceReport {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	// Return a copy to prevent external modifications
	reportsCopy := make([]ComplianceReport, len(s.reports))
	copy(reportsCopy, s.reports)
	return reportsCopy
}

// All returns an iterator over all reports (Go 1.24 iter package)
func (s *Store) All() iter.Seq[ComplianceReport] {
	return func(yield func(ComplianceReport) bool) {
		s.mu.RLock()
		reports := make([]ComplianceReport, len(s.reports))
		copy(reports, s.reports)
		s.mu.RUnlock()
		
		for _, report := range reports {
			if !yield(report) {
				return
			}
		}
	}
}

// Delete deletes a report by index (admin only)
func (s *Store) Delete(index int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if index < 0 || index >= len(s.reports) {
		return ErrNotFound
	}
	
	s.reports = append(s.reports[:index], s.reports[index+1:]...)
	return nil
}

// DeleteByPR deletes all reports for a specific PR
func (s *Store) DeleteByPR(repoName string, prNumber int) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	initialLen := len(s.reports)
	filtered := make([]ComplianceReport, 0, len(s.reports))
	
	for _, report := range s.reports {
		if !(report.RepoName == repoName && report.PRNumber == prNumber) {
			filtered = append(filtered, report)
		}
	}
	
	s.reports = filtered
	return initialLen - len(s.reports)
}

// Count returns the total number of reports
func (s *Store) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.reports)
}

// Clear clears all reports
func (s *Store) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reports = make([]ComplianceReport, 0)
}
