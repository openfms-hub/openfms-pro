#!/usr/bin/env python3
"""Collect read-only resource evidence for an isolated v1.90 run (stdlib only)."""
import argparse
import datetime
import json
import subprocess
import time


def command(args):
    result = subprocess.run(args, capture_output=True, text=True, timeout=30)
    if result.returncode:
        raise RuntimeError(f'{args[0:4]}: {result.stderr.strip()}')
    return result.stdout.strip()


def sample(project, compose_file):
    compose = ['docker', 'compose', '-p', project, '-f', compose_file]
    result = {'timestamp': datetime.datetime.now(datetime.timezone.utc).isoformat(), 'project': project}
    errors = []
    def collect(key, fn):
        try:
            result[key] = fn()
        except Exception as exc:
            errors.append({'field': key, 'error': str(exc)})
    def sql(query):
        return command(compose + ['exec', '-T', 'timescale', 'psql', '-U', 'openfms', '-d', 'openfms', '-tA', '-c', query])
    collect('database', lambda: json.loads(sql("SELECT json_build_object('rows',count(*),'unique_rows',count(distinct(device_id,ts,ingest_seq)),'devices',count(distinct observed_device_id),'db_bytes',pg_database_size(current_database()),'hypertable_bytes',hypertable_size('telemetry_observations'),'data_directory',current_setting('data_directory')) FROM telemetry_observations WHERE observed_device_id >= '990000190001' AND observed_device_id <= '990000190050';")))
    if 'database' in result:
        collect('pgdata_kib', lambda: int(command(compose + ['exec', '-T', 'timescale', 'du', '-sk', result['database']['data_directory']]).split()[0]))
    def connections():
        counts = {'established': 0, 'listen': 0, 'close_wait': 0}
        for path in ['/proc/net/tcp', '/proc/net/tcp6']:
            for line in command(compose + ['exec', '-T', 'gateway', 'cat', path]).splitlines()[1:]:
                fields = line.split()
                if fields[1].endswith(':1DBB'):
                    for state, label in [('01', 'established'), ('0A', 'listen'), ('08', 'close_wait')]:
                        counts[label] += fields[3] == state
        return counts
    collect('gateway_connections', connections)
    ids = command(['docker', 'ps', '-q', '--filter', f'label=com.docker.compose.project={project}']).split()
    collect('stats', lambda: [json.loads(line) for line in command(['docker', 'stats', '--no-stream', '--format', '{{json .}}'] + ids).splitlines()] if ids else [])
    result['errors'] = errors
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--project', required=True)
    parser.add_argument('--compose-file', required=True)
    parser.add_argument('--output', required=True)
    parser.add_argument('--report')
    parser.add_argument('--interval', type=int, default=60)
    parser.add_argument('--once', action='store_true')
    args = parser.parse_args()
    if args.project == 'deploy' or args.interval < 1:
        parser.error('requires isolated project and positive interval')
    while True:
        row = sample(args.project, args.compose_file)
        with open(args.output, 'a', encoding='utf-8') as stream:
            stream.write(json.dumps(row, ensure_ascii=False) + '\n')
        if args.once:
            return
        if args.report:
            try:
                with open(args.report, encoding='utf-8') as stream:
                    if any(line.startswith('result=') for line in stream):
                        return
            except FileNotFoundError:
                pass
        time.sleep(args.interval)


if __name__ == '__main__':
    main()
