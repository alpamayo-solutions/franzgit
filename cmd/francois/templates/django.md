## Django Guidelines

### Project Structure

- Apps organized in `/src/` directory
- Models in separate files: `models/<model>.py` (not single `models.py`)
- Model and Serializer typically in the same file
- Shared utilities in `/src/utils/` with subdirectories:
  - `views/` - Base views and CRUD helpers
  - `serializers/` - Base serializers
  - `decorators/` - Exception handling, swagger, permissions
  - `models/` - Custom fields (ULIDField)
  - `exceptions/` - Custom API errors

### Models

**ULID Primary Keys** (not auto-increment):
```python
from utils.models.ulid import ULIDField

class MyModel(models.Model):
    id = ULIDField(primary_key=True)
    created_at = models.DateTimeField(auto_now_add=True)
    updated_at = models.DateTimeField(auto_now=True)
    deleted_at = models.DateTimeField(default=None, null=True, blank=True)  # Soft delete
```

**Soft Delete Pattern**:
- Use `deleted_at` field, never hard delete by default
- Filter active records: `.filter(deleted_at__isnull=True)`
- Support hard delete via query param: `?hard_delete=true`

**Generic Metadata System**:
```python
from django.contrib.contenttypes.fields import GenericRelation

metadata = GenericRelation(
    "core.Metadata",
    content_type_field='content_type',
    object_id_field='object_id',
    related_query_name='mymodels'
)
```

### Views

**Use GenericApiView, NOT ViewSets**:
```python
from utils.views.generic_api_view import GenericApiView

class MyModelsView(GenericApiView):
    model = MyModel

    @catch_all_exceptions
    @setup_swagger_auto_schema_from_serializer(...)
    def get(self, request, format=None):
        return super().get(request)

    def post(self, request, format=None):
        return super().post(request)
```

**CRUD Helpers**:
```python
from utils.views.crud_helpers import get_object, post_object, patch_object, delete_object
```
- Auto-discovers serializer by convention: `{ModelName}Serializer`
- Returns `JsonResponse` directly (not DRF's `Response`)

**Soft Delete in Views**:
```python
def delete(self, request, pk, format=None):
    hard_delete = request.query_params.get("hard_delete", False)
    if hard_delete:
        return super().delete(request, query=Q(pk=pk))
    else:
        return super().patch(request, data={"deleted_at": timezone.now()}, query=Q(pk=pk))
```

### Serializers

**Use ModelSerializerWithMetadata for models with metadata**:
```python
from utils.serializers import ModelSerializerWithMetadata

class MyModelSerializer(ModelSerializerWithMetadata):
    class Meta:
        model = MyModel
        fields = '__all__'
```

**Multiple Serializers Per Model**:
- `MyModelSerializer` - Full detail
- `MyModelSummarySerializer` - List views with minimal data
- `MyModelCreateSerializer` - Write operations
- `MyModelExportSerializer` - Export/import operations

**Naming Convention**: Serializer must be named `{ModelName}Serializer` for auto-discovery.

### URL Routing

**ULID Path Converter**:
```python
from utils.url_converters import ULIDConverter
from django.urls import register_converter

register_converter(ULIDConverter, "ulid")

urlpatterns = [
    path("mymodels/", MyModelsView.as_view(), name="mymodels"),
    path("mymodels/<ulid:pk>/", MyModelView.as_view(), name="mymodel"),
]
```

### Decorators

**Exception Handling**:
```python
@catch_all_exceptions
def my_view_method(self, request):
    ...
```

**Swagger Documentation**:
```python
@setup_swagger_auto_schema_from_serializer(
    response_serializer=MyModelSerializer,
    operation="get",
    many=True,
    api_name="MyModel",
    summary="List my models",
)
def get(self, request):
    ...
```

**Role-Based Permissions**:
```python
@requires_role(Role.WRITER)
def post(self, request):
    ...
```

### Pagination

Manual pagination format (not DRF pagination classes):
```python
{
    "page_number": 1,
    "page_size": 50,
    "total": 100,
    "objects": [...]
}
```

Query params: `?page_number=1&page_size=50`

### Settings

Use python-decouple for environment configuration:
```python
from decouple import config

DEBUG = config("DEBUG", default=False, cast=bool)
DATABASE_URL = config("DATABASE_URL")
```

### Common Commands

```bash
python manage.py runserver
python manage.py makemigrations --name descriptive_name
python manage.py migrate
pytest
```
