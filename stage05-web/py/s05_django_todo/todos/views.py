from rest_framework import viewsets

from s05_django_todo.todos.models import Todo
from s05_django_todo.todos.serializers import TodoSerializer


class TodoViewSet(viewsets.ModelViewSet):
    queryset = Todo.objects.all().order_by("id")
    serializer_class = TodoSerializer
