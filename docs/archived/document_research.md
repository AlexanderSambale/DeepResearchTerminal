Each main research step should be documented so that you could stop and continue the process.

Save the research metadata from the config in a file.

```bash
[research]
TOPIC = """
Write a paper to discuss the influence of AI interaction on interpersonal
relations, considering AI's potential to fundamentally change how and why
individuals relate to each other.
"""
MAX_RESEARCHER_ITERATIONS = 15
MAX_CONCURRENT_RESEARCHERS = 3
RESULTS_DIRECTORY = "./results"
RESULT_DIRECTORY = "ai_influence"
```

Save the tavily TavilySearchRequest and TavilySearchResponse in a different file.

These files should be located under `ResultsDirectory/ResultDirectory/<filename>`.
