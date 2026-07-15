# Tavily result to markdown files

For every TavilyResult in TavilySearchResponse create a markdownfile with the title as title sanitized. Which has the following structure:

```md
---
score: <actual_score>
url: <actual_url>
date: <actual_PublishedDate>
---
# <actual title>

<actual_content>
```

Ignore "raw_content".

This file should be located in under the specified directory in ResearchConfig `ResultsDirectory/ResultDirectory/<title.md>`