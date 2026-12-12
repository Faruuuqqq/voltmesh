"""Failover smoke test for an isolated distributed Compose demo (STATIONS >= 10)."""
import os
import subprocess
import e2e

COMPOSE = ['docker', 'compose', '-f', 'compose.yaml', '-f', 'compose.distributed.yaml']


def run(*args):
    return subprocess.check_output(COMPOSE + list(args), text=True, timeout=60).strip()


def fleet():
    raw = run('exec', '-T', 'db', 'psql', '-U', 'cg', '-d', 'chargegrid', '-At', '-F', ',', '-c',
              'SELECT count(*) FILTER (WHERE online), count(DISTINCT gateway_owner) FILTER (WHERE online) FROM stations')
    return tuple(map(int, raw.split(',')))


def main():
    n = int(os.getenv('STATIONS', '20'))
    e2e.wait(lambda: fleet() == (n, 2), 120)
    print('Both gateway instances have connected stations', flush=True)
    try:
        run('stop', 'gateway-a')
        e2e.wait(lambda: fleet() == (n, 1), 120)
        print('All stations recovered on remaining gateway', flush=True)
        e2e.TOKEN = e2e.login('admin')
        station = e2e.api('stations')[0]['id']
        # A remote command must be acknowledged by the remaining gateway.
        result = e2e.api('stations/' + station + '/commands', {'evse': 1, 'action': 'ClearChargingProfile'})
        e2e.wait(lambda: e2e.api('commands/' + result['id'])['status'] == 'Accepted', 25)
        print('Remote command accepted after failover', flush=True)
    finally:
        run('start', 'gateway-a')
    print('PASS: distributed failover smoke test')


if __name__ == '__main__':
    main()
