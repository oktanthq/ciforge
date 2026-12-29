# CircleCI REST API

The [pipeline example](../../examples/circleci/main.go) looks up a project
pipeline by number and prints the workflows returned for its ID. It only
makes GET requests.

## Run the example

From the repository root, provide your CircleCI personal API token through
`CIRCLECI_TOKEN`. Use a project you can read and a pipeline number from that
project. For example, replace the slug and number in:

```sh
go run ./examples/circleci gh/example/project 42
```

Copy the project slug from CircleCI rather than guessing it from the
repository URL. Some integrations use `circleci/<organization-id>/<project-id>`
instead of a VCS prefix and names. See the [CircleCI API v2 reference](https://circleci.com/docs/api/v2/).

Example output:

```text
Pipeline #42: created
  build-and-test: success
  deploy: on_hold
```

The pipeline state and workflow statuses are separate. The example prints
`No workflows returned.` if the workflow list is empty.

## Pipelines and workflows

Paths below are relative to the default base URL, `https://circleci.com/api/v2`.

| Function | Method | Endpoint |
| --- | --- | --- |
| `GetAllPipelines` | GET | `/project/{project-slug}/pipeline` |
| `GetPipelineByNumber` | GET | `/project/{project-slug}/pipeline/{number}` |
| `GetPipelineByID` | GET | `/pipeline/{pipeline-id}` |
| `ListPipelineWorkflows` | GET | `/pipeline/{pipeline-id}/workflow` |
| `GetWorkflow` | GET | `/workflow/{workflow-id}` |
| `GetWorkflowJobs` | GET | `/workflow/{workflow-id}/job` |
