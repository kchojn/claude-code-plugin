---
type: llm
---
PASS if the report says that for most pages Claude does not see the full text because a separate model call reads the page and answers a question about it, and that a fetched copy is reused for 15 minutes, with a code.claude.com URL and quotes.
FAIL if it says Claude always receives the full page text, or one of the two points is missing.
