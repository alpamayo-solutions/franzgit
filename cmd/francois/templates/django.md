## Django Guidelines

### Project Structure

Follow Django's app-based architecture:
- Each feature should be its own Django app
- Keep apps focused and single-purpose
- Use `apps.py` for app configuration

### Models

- Always define `__str__` methods for admin readability
- Use `related_name` on ForeignKey and ManyToMany fields
- Add `db_index=True` for frequently queried fields
- Use model managers for complex queries
- Prefer `get_or_create` and `update_or_create` for upsert operations

### Views

- Use class-based views (CBVs) for CRUD operations
- Use function-based views for simple, one-off endpoints
- Keep business logic out of views - use services or model methods
- Always validate and sanitize user input

### Serializers (Django REST Framework)

- Use `ModelSerializer` as the default
- Define explicit `fields` lists (avoid `fields = '__all__'`)
- Use `read_only_fields` for computed or auto-generated fields
- Create separate serializers for list vs detail views when needed

### Migrations

- Never edit migrations manually unless absolutely necessary
- Use `--name` flag to give migrations descriptive names: `python manage.py makemigrations --name add_user_profile`
- Test migrations both forward and backward before committing

### Testing

- Use `pytest-django` with fixtures
- Use `factory_boy` for test data generation
- Test views with `APIClient` for DRF endpoints
- Keep test databases isolated with `@pytest.mark.django_db`

### Common Commands

```bash
# Run development server
python manage.py runserver

# Run tests
pytest

# Make migrations
python manage.py makemigrations

# Apply migrations
python manage.py migrate

# Create superuser
python manage.py createsuperuser
```
