from django.contrib import admin
from django.urls import include, path
from rest_framework.routers import DefaultRouter

from s05_django_todo.todos.views import TodoViewSet

router = DefaultRouter(trailing_slash=False)
router.register(r"api/v1/todos", TodoViewSet, basename="todo")

urlpatterns = [
    path("admin/", admin.site.urls),
    path("", include(router.urls)),
]
