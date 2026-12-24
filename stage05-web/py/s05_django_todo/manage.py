#!/usr/bin/env python
"""Django 管理入口：makemigrations / migrate / runserver / check。"""

import os
import sys

if __name__ == "__main__":
    os.environ.setdefault("DJANGO_SETTINGS_MODULE", "s05_django_todo.settings")
    from django.core.management import execute_from_command_line

    execute_from_command_line(sys.argv)
