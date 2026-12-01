### About the project:
This is a cloud-native AI harness that uses AI models from https://plus.alem.ai. On each session an agent works only on a github repository. Sessions are not persistent. At the start of each session an agent spins up a container where it clone a repository. The agent has access to shell, so it can work fully autonomously. once the session is finished, container is deleted, so ask the agent to push the changes.
The project consists of 4 modules: 
- **agents**: an orchestration layers that manages a container and a model, handles tool calls and a conversation hisotory.
- **cmd**: entry point to the program. each sub-directory a different entry point (cli, server, etc).
- **containers**: containerization layer. handles container specific logic, exposing simple API to interact with containers.
- **models**: an LLM client, responsible for communicating with an AI model.
Both **containers** and **models** modules have providers sub-directory where each directory implements adapters for a specific provider. for example, docker for containers, openai for models. note that the openai sub-directory is not for OpenAI's models only, but rather for OpenAI API compatable APIs.

### How to start:
- build a docker image from Dockerfile called "yerke-imagines".
- set the environment variables.
- run the program with GitHub repository URL as an argument. make sure that the URL is HTTPS and not SSH.
Exmaple:
```
cd ./cmd/cli
go run . "https_repo_url"
```

### Environemnt variables:
- **API_KEY** - API key from plus.alem.ai
- **MODEL** - model name from plus.alem.ai
- **GH_TOKEN** - GitHub token for agent to access a repository

### Example prompt to test:
study the project and create a file called PLAN.md. the file should contain top 5 improvements that the project needs and a plan to implement those. once you are done commit and push the changes.
