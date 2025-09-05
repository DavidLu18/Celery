import os
import sys
import subprocess

def main():
    try:
        import redis
        r = redis.Redis(host='localhost', port=6379, db=0)
        r.ping()
        print("✓ Redis connection OK")
    except Exception as e:
        print(f"❌ Không thể kết nối Redis: {e}")
        print("Hãy chạy: docker-compose up -d")
        sys.exit(1)
    cmd = [
        'celery',
        '-A', 'celery_app',
        'worker',
        '--loglevel=info',
        '--concurrency=2',
        '--prefetch-multiplier=1',
        '--without-heartbeat',
        '--without-gossip',
        '--without-mingle'
    ]
    
    print("Đang khởi động Celery worker...")
    print(f"Command: {' '.join(cmd)}")
    print("Nhấn Ctrl+C để dừng worker\n")
    
    try:
        subprocess.run(cmd, check=True)
    except KeyboardInterrupt:
        print("\n👋 Dừng Celery worker...")
    except subprocess.CalledProcessError as e:
        print(f"❌ Lỗi khi chạy worker: {e}")
        sys.exit(1)

if __name__ == '__main__':
    main()
