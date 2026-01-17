## Python Package Guidelines

### Tech Stack

- **Python 3.10+** (minimum supported version)
- **setuptools** with modern `pyproject.toml` configuration
- **Ruff** for linting and formatting
- **pytest** for testing
- **Azure Pipelines** for CI/CD

### Package Structure

Use the **src layout** (PEP 517 standard):

```
package-name/
├── src/
│   └── package_name/
│       ├── __init__.py
│       ├── client.py
│       ├── utils/
│       │   ├── __init__.py
│       │   └── helpers.py
│       └── models/
│           ├── __init__.py
│           └── base.py
├── tests/
│   ├── __init__.py
│   ├── conftest.py
│   └── test_client.py
├── pyproject.toml
├── README.md
├── LICENSE
└── .gitignore
```

### Naming Conventions

- **Package name** (PyPI): kebab-case (`my-package-name`)
- **Import name**: snake_case (`my_package_name`)
- **Modules**: snake_case (`my_module.py`)
- **Classes**: PascalCase (`MyClass`)
- **Functions/variables**: snake_case (`my_function`)
- **Constants**: UPPER_SNAKE_CASE (`MAX_RETRIES`)

### pyproject.toml

```toml
[build-system]
requires = ["setuptools>=68", "wheel"]
build-backend = "setuptools.build_meta"

[project]
name = "package-name"
version = "0.1.0"
description = "Package description"
readme = "README.md"
license = { text = "MIT" }
requires-python = ">=3.10"
authors = [
    { name = "Alpamayo Solutions", email = "dev@alpamayo.ch" }
]
classifiers = [
    "Development Status :: 4 - Beta",
    "Intended Audience :: Developers",
    "License :: OSI Approved :: MIT License",
    "Programming Language :: Python :: 3",
    "Programming Language :: Python :: 3.10",
    "Programming Language :: Python :: 3.11",
    "Programming Language :: Python :: 3.12",
]
dependencies = [
    # Runtime dependencies here
]

[project.optional-dependencies]
dev = [
    "build",
    "twine",
    "pytest",
    "pytest-cov",
    "ruff",
    "mypy",
]

[tool.setuptools.packages.find]
where = ["src"]

[tool.setuptools.package-dir]
"" = "src"

[tool.ruff]
target-version = "py310"
line-length = 110

[tool.ruff.lint]
ignore = ["E402", "E501", "F403"]
fixable = [
    "A", "B", "C", "D", "E", "F", "G", "I", "N", "Q", "S", "T", "W",
    "ANN", "ARG", "BLE", "COM", "DJ", "DTZ", "EM", "ERA", "EXE", "FBT",
    "ICN", "INP", "ISC", "NPY", "PD", "PGH", "PIE", "PL", "PT", "PTH",
    "PYI", "RET", "RSE", "RUF", "SIM", "SLF", "TCH", "TID", "TRY", "UP", "YTT"
]

[tool.pytest.ini_options]
testpaths = ["tests"]
pythonpath = ["src"]

[tool.mypy]
python_version = "3.10"
warn_return_any = true
warn_unused_configs = true
ignore_missing_imports = true
```

### Type Hints

Use comprehensive type annotations on all public APIs:

```python
from typing import Optional, Dict, Any, Callable, List

def process_data(
    data: Dict[str, Any],
    callback: Optional[Callable[[str], None]] = None,
    max_retries: int = 3
) -> List[str]:
    """Process data with optional callback.

    Args:
        data: Input data dictionary.
        callback: Optional callback function.
        max_retries: Maximum retry attempts.

    Returns:
        List of processed items.
    """
    results: List[str] = []
    # implementation
    return results
```

### Logging

Use the standard logging module with module-level loggers:

```python
import logging

logger = logging.getLogger(__name__)

class Client:
    def connect(self) -> None:
        logger.debug("Attempting connection...")
        try:
            # connection logic
            logger.info("Connected successfully")
        except Exception as e:
            logger.error("Connection failed: %s", e)
            raise
```

### Version Management

**Option 1: Static version** (for independent packages)
```toml
[project]
version = "0.1.0"
```

**Option 2: Derived version** (for SDK wrappers tied to an API client)
```python
# setup.py - when version must match a dependency
from api_client import __version__ as api_version
setup(version=api_version)
```

Version is auto-bumped by CI/CD:
- **main branch**: Bumps minor version (0.1.0 → 0.2.0)
- **other branches**: Bumps patch version (0.1.0 → 0.1.1)
- **collision handling**: Appends `.post{BuildId}` suffix

### Azure Pipelines CI/CD

**azure-pipelines.yml:**

```yaml
trigger:
  branches:
    include:
      - main
      - staging

pr:
  autoCancel: true
  drafts: false
  branches:
    include:
      - main
      - staging

variables:
  pythonVersion: "3.10"
  feedName: "your-azure-feed"

stages:
  - stage: Test
    jobs:
      - template: templates/python-lint-security.yml@templates
        parameters:
          pythonVersion: $(pythonVersion)

  - stage: Build
    dependsOn: Test
    condition: and(succeeded(), ne(variables['Build.Reason'], 'PullRequest'))
    jobs:
      - job: BuildAndPublish
        pool:
          vmImage: "ubuntu-latest"
        steps:
          - task: UsePythonVersion@0
            inputs:
              versionSpec: $(pythonVersion)
            displayName: "Use Python $(pythonVersion)"

          - script: |
              python -m pip install --upgrade pip
              pip install build twine
            displayName: "Install build tools"

          - script: |
              python scripts/bump_version.py
            displayName: "Bump version"

          - script: |
              python -m build
            displayName: "Build distributions"

          - script: |
              twine check dist/*
            displayName: "Validate distributions"

          - task: TwineAuthenticate@1
            inputs:
              artifactFeed: $(feedName)
            displayName: "Authenticate to feed"

          - script: |
              twine upload -r $(feedName) --config-file $(PYPIRC_PATH) dist/*
            displayName: "Publish to Azure Artifacts"
```

**Version bump script (scripts/bump_version.py):**

```python
#!/usr/bin/env python3
"""Bump package version based on existing versions in feed."""
import subprocess
import sys
from pathlib import Path

def get_existing_versions(package_name: str, feed_url: str) -> list[str]:
    """Query existing versions from Azure feed."""
    # Implementation to query feed
    pass

def bump_version(current: str, branch: str) -> str:
    """Bump version based on branch."""
    major, minor, patch = map(int, current.split("."))
    if branch == "main":
        return f"{major}.{minor + 1}.0"
    return f"{major}.{minor}.{patch + 1}"

if __name__ == "__main__":
    # Read current version, bump, write back
    pass
```

### Testing

```python
# tests/conftest.py
import pytest

@pytest.fixture
def sample_data():
    return {"key": "value"}

# tests/test_client.py
def test_process_data(sample_data):
    from package_name.client import process_data
    result = process_data(sample_data)
    assert isinstance(result, list)
```

### Common Patterns

**Singleton client:**
```python
class Client:
    _instance: Optional["Client"] = None

    def __new__(cls, *args, **kwargs):
        if cls._instance is None:
            cls._instance = super().__new__(cls)
        return cls._instance
```

**Authentication manager (strategy pattern):**
```python
from abc import ABC, abstractmethod

class AuthManager(ABC):
    @abstractmethod
    def get_token(self) -> str:
        pass

class MicrosoftAuthManager(AuthManager):
    def __init__(self, client_id: str, tenant_id: str):
        self.client_id = client_id
        self.tenant_id = tenant_id

    def get_token(self) -> str:
        # MSAL implementation
        pass
```

**Generic API wrapper:**
```python
from typing import TypeVar, Generic

T = TypeVar("T")

class ApiElement(Generic[T]):
    def __init__(self, endpoint: str, model: type[T]):
        self.endpoint = endpoint
        self.model = model

    def get(self, id: str) -> T:
        # Fetch and deserialize
        pass
```

### Common Commands

```bash
# Install in development mode
pip install -e ".[dev]"

# Run tests
pytest

# Run tests with coverage
pytest --cov=package_name

# Lint
ruff check src/

# Format
ruff format src/

# Type check
mypy src/

# Build distributions
python -m build

# Validate distributions
twine check dist/*
```

### Dependencies

Common dependencies used across projects:
- **msal** - Microsoft authentication
- **pandas** - Data manipulation
- **requests** - HTTP client
- **pydantic** - Data validation (optional)

For SDK packages wrapping an API client:
```toml
dependencies = [
    "your-api-client>=1.0.0",
    "msal>=1.20.0",
    "pandas>=2.0.0",
]
```
