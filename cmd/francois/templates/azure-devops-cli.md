## Azure DevOps Pipelines Guidelines

### Build Naming Convention

Use a consistent naming pattern for builds:

```yaml
name: $(SourceBranchName)_$(Date:yyyyMMdd)_$(Rev:r)
```

This produces builds like `main_20250117_1`, `feature-auth_20250117_2`.

### Trigger Configuration

**Branch and tag triggers:**
```yaml
trigger:
  branches:
    include:
      - main
      - staging
      - release*
  tags:
    include:
      - "*"
```

**Pull request triggers:**
```yaml
pr:
  autoCancel: "true"
  branches:
    include:
      - main
      - staging
      - release*
  drafts: "false"
```

### Variable Patterns

**Standard variables:**
```yaml
variables:
  - name: REPOSITORY_NAME
    value: "myregistry.azurecr.io/project/service"
  - name: CONNECTOR
    value: my-acr-service-connection
  - name: TAG
    value: "$(Build.BuildNumber)"
  - name: ENVIRONMENT
    value: "production"
  - group: MyProjectSecrets  # Variable group for secrets
```

**Conditional Docker version extraction from tags:**
```yaml
variables:
  - name: DOCKER_MAJOR_VERSION
    ${{ if startsWith(variables['Build.SourceBranch'], 'refs/tags/v') }}:
      value: $[split(replace(variables['Build.SourceBranch'], 'refs/tags/v', ''), '.')[0]]
    ${{ if not(startsWith(variables['Build.SourceBranch'], 'refs/tags/v')) }}:
      value: "X"
  - name: DOCKER_MINOR_VERSION
    ${{ if startsWith(variables['Build.SourceBranch'], 'refs/tags/v') }}:
      value: $[split(replace(variables['Build.SourceBranch'],'refs/tags/v',''), '.')[1]]
    ${{ if not(startsWith(variables['Build.SourceBranch'], 'refs/tags/v')) }}:
      value: "X"
  - name: DOCKER_PATCH_VERSION
    ${{ if startsWith(variables['Build.SourceBranch'], 'refs/tags/v') }}:
      value: $[split(replace(variables['Build.SourceBranch'],'refs/tags/v',''), '.')[2]]
    ${{ if not(startsWith(variables['Build.SourceBranch'], 'refs/tags/v')) }}:
      value: "X"
```

### Template Repository

Reference shared templates from a central repository:

```yaml
resources:
  repositories:
    - repository: templates
      type: git
      name: "organization/cicd"
      ref: refs/heads/main
```

**Using templates:**
```yaml
stages:
  - stage: Testing
    displayName: Testing 🧪
    jobs:
      - template: templates/lint.yml@templates
        parameters:
          LANGUAGES: "python"

      - template: templates/security.yml@templates
        parameters:
          LANGUAGES: "python"

  - stage: Deployment
    displayName: Deploying 🚀
    dependsOn: Testing
    condition: and(succeeded(), ne(variables['ENVIRONMENT'], '-'))
    jobs:
      - template: templates/docker-deploy.yml@templates
        parameters:
          CONNECTOR: ${{ variables.CONNECTOR }}
          REPOSITORY_NAME: ${{ variables.REPOSITORY_NAME }}
          USE_CROSSPLATFORM: false
          ENVIRONMENT: ${{ variables.ENVIRONMENT }}
```

### Docker Tagging Strategy

**Semantic versioning from git tags:**
```yaml
- template: templates/docker-deploy.yml@templates
  parameters:
    CONNECTOR: ${{ variables.CONNECTOR }}
    REPOSITORY_NAME: ${{ variables.REPOSITORY_NAME }}
    ${{ if startsWith(variables['Build.SourceBranch'], 'refs/tags/v') }}:
      TAGS:
        - "latest"
        - "$(Build.BuildNumber)"
        - "$(Build.SourceBranchName)"
        - "v$(DOCKER_MAJOR_VERSION)"
        - "v$(DOCKER_MAJOR_VERSION).$(DOCKER_MINOR_VERSION)"
        - "v$(DOCKER_MAJOR_VERSION).$(DOCKER_MINOR_VERSION).$(DOCKER_PATCH_VERSION)"
    ${{ if not(startsWith(variables['Build.SourceBranch'], 'refs/tags/v')) }}:
      TAGS:
        - "latest"
        - "$(Build.BuildNumber)"
        - "$(Build.SourceBranchName)"
```

This produces tags like:
- Branch builds: `latest`, `main_20250117_1`, `main`
- Tag builds (v1.2.3): `latest`, `v1.2.3`, `v1`, `v1.2`

### Multi-Dockerfile Deployments

Deploy multiple images from one repo with different Dockerfiles:

```yaml
stages:
  - stage: Deployment
    jobs:
      - template: templates/docker-deploy.yml@templates
        parameters:
          REPOSITORY_NAME: "myregistry.azurecr.io/project/service-a"
          DOCKERFILE: "Dockerfile.a"
          JOB_NAME: "DeployServiceA"
          ARTIFACT_NAME: "DockerImages-A"
          # ... other params

      - template: templates/docker-deploy.yml@templates
        parameters:
          REPOSITORY_NAME: "myregistry.azurecr.io/project/service-b"
          DOCKERFILE: "Dockerfile.b"
          JOB_NAME: "DeployServiceB"
          ARTIFACT_NAME: "DockerImages-B"
          # ... other params
```

### Python Package Publishing

**Publish to Azure Artifacts PyPI feed:**
```yaml
variables:
  - name: PYPI_FEED_URL
    value: "pkgs.dev.azure.com/organization/_packaging/feedname/pypi/upload/"
  - name: PYPI_SIMPLE_URL
    value: "pkgs.dev.azure.com/organization/_packaging/feedname/pypi/simple/"
  - name: FEED_USERNAME
    value: "organization"

stages:
  - stage: Publish
    jobs:
      - job: BuildAndPublish
        steps:
          - task: UsePythonVersion@0
            inputs:
              versionSpec: "3.x"
              addToPath: true

          - script: |
              python -m pip install --upgrade pip
              python -m pip install build twine
            displayName: Install build tooling

          - script: python -m build
            displayName: Build distributions

          - script: twine check dist/*
            displayName: Validate distributions

          - script: |
              python -m twine upload \
                --non-interactive \
                --repository-url https://$(PYPI_FEED_URL) \
                -u $(FEED_USERNAME) \
                -p $(feed-token) \
                dist/*
            displayName: Publish to Azure PyPI feed
```

**Auto-increment version from feed:**
```yaml
- script: |
    python - <<'PY'
    import os, re, subprocess
    from pathlib import Path

    package = "my-package"
    username = os.environ["FEED_USERNAME"]
    password = os.environ["PYPI_PASSWORD"]
    index_url = f"https://{username}:{password}@{os.environ['PYPI_SIMPLE_URL']}"

    result = subprocess.run(
        ["python", "-m", "pip", "index", "versions", package,
         "--disable-pip-version-check", "--index-url", index_url],
        capture_output=True, text=True, check=False
    )
    match = re.search(r"\(([^)]+)\)", result.stdout + result.stderr)
    current = match.group(1).strip() if match else "0.0.0"

    parts = [int(p) for p in current.split(".")]
    while len(parts) < 3:
        parts.append(0)

    branch = os.environ.get("BUILD_SOURCEBRANCHNAME", "").lower()
    if branch == "main":
        parts[1] += 1
        parts[2] = 0
    else:
        parts[2] += 1

    new_version = ".".join(str(p) for p in parts[:3])
    path = Path("pyproject.toml")
    content = path.read_text()
    updated = re.sub(r'version\s*=\s*"[^\"]+\"', f'version = \"{new_version}\"', content, count=1)
    path.write_text(updated)
    print(f"Bumped version: {current} -> {new_version}")
    PY
  displayName: Determine version
  env:
    PYPI_PASSWORD: $(feed-token)
```

### npm Package Publishing

**Publish to Azure Artifacts npm feed:**
```yaml
variables:
  - name: FEED_URL
    value: "pkgs.dev.azure.com/organization/_packaging/feedname/npm/"

steps:
  - script: |
      npm config set registry https://$(FEED_URL)registry/
      npm config set //$(FEED_URL):username=$(FEED_USERNAME)
      npm config set //$(FEED_URL)registry/:username=$(FEED_USERNAME)
      npm config set //$(FEED_URL):_password=$(feed-token-base64)
      npm config set //$(FEED_URL)registry/:_password=$(feed-token-base64)
    displayName: Configure npm registry

  # Beta tag for non-main branches
  - task: Npm@1
    displayName: Publish npm beta
    condition: and(succeeded(), ne(variables['Build.SourceBranchName'], 'main'))
    inputs:
      command: "custom"
      workingDir: "package-dir"
      customCommand: "publish --tag beta"
      customRegistry: "useFeed"
      customFeed: "$(feed-guid)"

  - task: Npm@1
    displayName: Publish npm
    condition: and(succeeded(), eq(variables['Build.SourceBranchName'], 'main'))
    inputs:
      command: "custom"
      workingDir: "package-dir"
      customCommand: "publish"
      customRegistry: "useFeed"
      customFeed: "$(feed-guid)"
```

### OpenAPI Client Generation

**Generate and publish API clients from running API:**
```yaml
- stage: Artifacts
  displayName: Publishing Artifacts 📦
  dependsOn: Deployment
  jobs:
    - job: GenerateLibraries
      displayName: Generate API Libraries
      condition: and(succeeded(), ne(variables['Build.Reason'], 'PullRequest'))
      steps:
        # Pull and start the API container
        - task: Docker@2
          displayName: Docker Login
          inputs:
            command: "login"
            containerRegistry: "$(CONNECTOR)"

        - script: docker pull $(REPOSITORY_NAME):$(TAG)
          displayName: Pull Docker Image

        - script: |
            # Start database
            docker run -d --name db -p 5432:5432 \
              -e POSTGRES_DB=mydb \
              -e POSTGRES_USER=user \
              -e POSTGRES_PASSWORD=pass \
              postgres:16

            # Wait for database
            sleep 10

            # Start API
            docker run -d --name api -p 8000:80 \
              -e DATABASE_URL=postgres://user:pass@host.docker.internal:5432/mydb \
              $(REPOSITORY_NAME):$(TAG)

            # Wait for API
            sleep 10

            # Generate clients
            npm install -g @openapitools/openapi-generator-cli

            openapi-generator-cli generate \
              -i http://localhost:8000/docs/swagger.yaml \
              -g typescript-fetch \
              -o output-typescript \
              --additional-properties=npmName=@org/api-client,npmVersion=$VERSION \
              --skip-validate-spec

            openapi-generator-cli generate \
              -i http://localhost:8000/docs/swagger.yaml \
              -g python \
              -o output-python \
              --additional-properties=packageName=api_client,packageVersion=$VERSION \
              --skip-validate-spec
          displayName: Generate API clients

        - task: PublishBuildArtifacts@1
          displayName: Publish TypeScript Client
          inputs:
            pathToPublish: output-typescript
            artifactName: api-client-typescript

        - task: PublishBuildArtifacts@1
          displayName: Publish Python Client
          inputs:
            pathToPublish: output-python
            artifactName: api-client-python
```

### Pipeline Triggers (Deployment Pipeline)

**Trigger deployment when upstream pipelines complete:**
```yaml
trigger: none  # No direct triggers

resources:
  pipelines:
    - pipeline: api
      project: myproject
      source: project/api
      trigger:
        branches:
          - main

    - pipeline: ui
      project: myproject
      source: project/ui
      trigger:
        branches:
          - main

stages:
  - stage: Deploy
    jobs:
      - job: UpdateTags
        steps:
          - checkout: self
            persistCredentials: true

          - script: |
              git config --global user.email "devops@company.com"
              git config --global user.name "Azure Pipeline"

              if [ "$(Build.TriggeredBy.BuildId)" == "$(resources.pipeline.api.runId)" ]; then
                echo "Triggered by API pipeline"
                sed -i "s/API_TAG=.*/API_TAG=$(resources.pipeline.api.runName)/" .env.deployment
                git add .env.deployment
                git commit -m "[auto] update api tag"
                git push origin HEAD:$(Build.SourceBranch)
              fi
            displayName: Update deployment tags
```

### Multi-Repository Checkout

**Build docs from multiple repos:**
```yaml
resources:
  repositories:
    - repository: templates
      type: git
      name: "organization/cicd"
      ref: refs/heads/main
    - repository: api
      type: git
      name: "project/api"
      ref: $(Build.SourceBranch)
    - repository: sdk
      type: git
      name: "project/sdk"
      ref: $(Build.SourceBranch)

stages:
  - stage: Build
    jobs:
      - job: BuildDocs
        steps:
          - checkout: self
            path: docs
            displayName: Checkout Docs

          - checkout: api
            path: api
            displayName: Checkout API

          - checkout: sdk
            path: sdk
            displayName: Checkout SDK

          - script: |
              # All repos available under $(Pipeline.Workspace)
              ls -la $(Pipeline.Workspace)/docs
              ls -la $(Pipeline.Workspace)/api
              ls -la $(Pipeline.Workspace)/sdk
            displayName: List checkouts
```

### Docker Build Args for Private Feeds

**Pass feed tokens to Dockerfile:**
```yaml
- template: templates/docker-deploy.yml@templates
  parameters:
    DOCKER_ARGS: "--build-arg FEED_TOKEN=$(feed-token)"
    # ... other params
```

**In Dockerfile:**
```dockerfile
ARG FEED_TOKEN
RUN pip install -r requirements.txt --extra-index-url https://${FEED_TOKEN}@pkgs.dev.azure.com/...
```

### Common Stage Conditions

```yaml
stages:
  - stage: Test
    # Always runs

  - stage: Deploy
    dependsOn: Test
    condition: and(succeeded(), ne(variables['Build.Reason'], 'PullRequest'))
    # Runs after Test, not on PRs

  - stage: Production
    dependsOn: Deploy
    condition: and(succeeded(), eq(variables['Build.SourceBranchName'], 'main'))
    # Only on main branch
```

### Variable Groups

Store secrets in Library variable groups:
- `feed-token` - Azure Artifacts PAT
- `feed-token-base64` - Base64 encoded PAT for npm
- `acr-token` - Azure Container Registry token
- `mqtt-password` - Service passwords

Reference in pipeline:
```yaml
variables:
  - group: MyProjectSecrets
```

### Useful Predefined Variables

| Variable | Description |
|----------|-------------|
| `$(Build.BuildNumber)` | Build name from `name:` field |
| `$(Build.BuildId)` | Unique numeric build ID |
| `$(Build.SourceBranch)` | Full ref (refs/heads/main) |
| `$(Build.SourceBranchName)` | Short name (main) |
| `$(Build.Reason)` | PullRequest, IndividualCI, Manual |
| `$(System.DefaultWorkingDirectory)` | Pipeline workspace |
| `$(Pipeline.Workspace)` | Root workspace path |
