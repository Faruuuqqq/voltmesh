"""Provision disposable PostgreSQL and Redis for the existing Go integration tests."""
import os
import subprocess
import time
from testcontainers.core.container import DockerContainer

def ready(container, command):
    until=time.monotonic()+90
    while time.monotonic()<until:
        result=container.get_wrapped_container().exec_run(command)
        if result.exit_code==0:
            return
        time.sleep(1)
    raise RuntimeError("Container readiness failed: "+str(command))

def main():
    postgres=(DockerContainer("postgres:17-alpine")
              .with_env("POSTGRES_USER","postgres")
              .with_env("POSTGRES_PASSWORD","integration-only")
              .with_env("POSTGRES_DB","cgtest")
              .with_exposed_ports(5432))
    redis=DockerContainer("redis:7.4-alpine").with_exposed_ports(6379)
    with postgres, redis:
        ready(postgres,["pg_isready","-h","127.0.0.1","-U","postgres","-d","cgtest"])
        ready(redis,["redis-cli","ping"])
        pg_host=postgres.get_container_host_ip()
        pg_port=postgres.get_exposed_port(5432)
        redis_host=redis.get_container_host_ip()
        redis_port=redis.get_exposed_port(6379)
        env=dict(os.environ,TEST_DATABASE_URL=f"postgres://postgres:integration-only@{pg_host}:{pg_port}/cgtest?sslmode=disable",
                 TEST_REDIS_URL=f"redis://{redis_host}:{redis_port}/0")
        subprocess.run(["go","test","-race","-count=1","-timeout=180s",
                        "./internal/csms","./internal/coordination","./internal/dispatchrpc"],
                       env=env,check=True)
    print("PASS: disposable dependency integration suite")

if __name__=="__main__":
    main()
