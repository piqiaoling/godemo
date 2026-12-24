from s06_celery.tasks import celery_app, send_email


def test_send_email_eager():
    celery_app.conf.task_always_eager = True
    celery_app.conf.task_eager_propagates = True
    result = send_email.delay("a@b.com", "你好")
    assert result.get(timeout=5) == "sent '你好' to a@b.com"
