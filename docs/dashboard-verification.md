# Dashboard verification

Use this checklist when confirming that godevtool output is visible and current.

1. Start a small Go program with godevtool enabled and open the dashboard.
2. Emit one known log message and confirm that it appears with the expected level.
3. Make one HTTP request and confirm that the request is recorded.
4. Refresh the dashboard and check that recent entries are still available if the program is running.
5. Record the Go version and browser with any dashboard problem report.

Testing one known event at a time makes missing or duplicated output easier to spot.
