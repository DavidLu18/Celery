from celery_app import app
import logging
import time

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)


@app.task(bind=True, name='arithmetic.add')
def add(self, a: float, b: float) -> dict:
    try:
        time.sleep(0.1)
        result = a + b
        task_id = self.request.id
        
        print(f"✅ EXECUTING ADD: {a} + {b} = {result}")
        logger.info(f"Task {task_id}: Executing ADD({a}, {b}) = {result}")
        
        return {
            "operation": "addition",
            "arguments": {"a": a, "b": b},
            "result": result,
            "task_id": task_id,
            "status": "success"
        }
    except Exception as exc:
        logger.error(f"Task {self.request.id}: Error in ADD - {str(exc)}")
        raise self.retry(exc=exc, countdown=60, max_retries=3)


@app.task(bind=True, name='arithmetic.subtract')
def subtract(self, a: float, b: float) -> dict:
    try:
        time.sleep(0.1)
        result = a - b
        task_id = self.request.id
        
        print(f"✅ EXECUTING SUBTRACT: {a} - {b} = {result}")
        logger.info(f"Task {task_id}: Executing SUBTRACT({a}, {b}) = {result}")
        
        return {
            "operation": "subtraction",
            "arguments": {"a": a, "b": b},
            "result": result,
            "task_id": task_id,
            "status": "success"
        }
    except Exception as exc:
        logger.error(f"Task {self.request.id}: Error in SUBTRACT - {str(exc)}")
        raise self.retry(exc=exc, countdown=60, max_retries=3)


@app.task(bind=True, name='arithmetic.multiply')
def multiply(self, a: float, b: float) -> dict:
    try:
        time.sleep(0.1)
        result = a * b
        task_id = self.request.id
        
        print(f"✅ EXECUTING MULTIPLY: {a} × {b} = {result}")
        logger.info(f"Task {task_id}: Executing MULTIPLY({a}, {b}) = {result}")
        
        return {
            "operation": "multiplication",
            "arguments": {"a": a, "b": b},
            "result": result,
            "task_id": task_id,
            "status": "success"
        }
    except Exception as exc:
        logger.error(f"Task {self.request.id}: Error in MULTIPLY - {str(exc)}")
        raise self.retry(exc=exc, countdown=60, max_retries=3)


@app.task(bind=True, name='arithmetic.divide')
def divide(self, a: float, b: float) -> dict:
    try:
        time.sleep(0.1)
        
        if b == 0:
            raise ValueError("Cannot divide by zero")
        
        result = a / b
        task_id = self.request.id
        
        print(f"✅ EXECUTING DIVIDE: {a} ÷ {b} = {result}")
        logger.info(f"Task {task_id}: Executing DIVIDE({a}, {b}) = {result}")
        
        return {
            "operation": "division",
            "arguments": {"a": a, "b": b},
            "result": result,
            "task_id": task_id,
            "status": "success"
        }
    except ValueError as ve:
        logger.error(f"Task {self.request.id}: Division by zero error")
        return {
            "operation": "division",
            "arguments": {"a": a, "b": b},
            "result": None,
            "task_id": self.request.id,
            "status": "error",
            "error": str(ve)
        }
    except Exception as exc:
        logger.error(f"Task {self.request.id}: Error in DIVIDE - {str(exc)}")
        raise self.retry(exc=exc, countdown=60, max_retries=3)
