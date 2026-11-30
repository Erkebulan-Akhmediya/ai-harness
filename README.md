### About the project:
This is a cloud-native AI harness that uses AI models from https://plus.alem.ai.

### How to start:
- build a docker image from Dockerfile called "yerke-imagines".
- use that image to crate and start a container called "yerke-contains".

### Environemnt variables:
- **API_KEY** - API key from plus.alem.ai
- **MODEL** - model name from plus.alem.ai
- **GH_TOKEN** - GitHub token for agent to access a repository

### Usage:
```
go run . "https_url_to_repo"
```

### Example prompt to test:
study the project and create a file called PLAN.md. the file should contain top 5 improvements that the project needs and a plan to implement those. once you are done commit and push the changes.

TODOs:
- fix TODOs left in the code
- improve tool related architecture. current implementation requires changes in 2 places to change one tool.
