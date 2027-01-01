### Keep expiry tests valid across calendar years
- Compute session, token, lock and subscription deadlines from the test clock so the fixtures still exercise caching, authentication and renewal after their former expiry dates.
- Check the Claude reset cap with a timestamp eight days ahead and bound the expected result by the times immediately before and after parsing.
