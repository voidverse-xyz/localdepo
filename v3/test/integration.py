#!/usr/bin/env python3
"""Exercise the production image using disposable containers and Docker volumes."""
import argparse
import base64
from contextlib import contextmanager
import http.client
import json
import os
import re
from pathlib import Path
import subprocess
import time
import uuid

PASSWORD = 'test-dashboard-password'
SECRET = 'localdepo-v3-test-session-secret-at-least-32-bytes'
PIXEL = base64.b64decode(
    'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jRZkAAAAASUVORK5CYII='
)
TEST_DIR = Path(__file__).resolve().parent


def docker(*args, timeout=40, check=True):
    return subprocess.run(['docker', *args], capture_output=True, text=True,
                          check=check, timeout=timeout).stdout.strip()


def request(port, path, method='GET', data=None, cookie=None, headers=None):
    headers = dict(headers or {})
    if data is not None and not isinstance(data, bytes):
        data = json.dumps(data).encode()
        headers['Content-Type'] = 'application/json'
    if cookie:
        headers['Cookie'] = cookie
    conn = http.client.HTTPConnection('127.0.0.1', port, timeout=45)
    try:
        conn.request(method, path, data, headers)
        response = conn.getresponse()
        return response.status, response.headers, response.read()
    finally:
        conn.close()


def read_json(port, path, method='GET', data=None, cookie=None, status=200, headers=None):
    code, _, content = request(port, path, method, data, cookie, headers)
    assert code == status, (method, path, code, content[:350])
    return json.loads(content)


def upload(port, cookie=None, status=201):
    payload = (b'--image\r\nContent-Disposition: form-data; name="file"; filename="test.png"\r\n'
               b'Content-Type: image/png\r\n\r\n' + PIXEL + b'\r\n--image--\r\n')
    result = read_json(port, '/api/upload', 'POST', payload, cookie, status,
                       {'Content-Type': 'multipart/form-data; boundary=image'})
    assert request(port, result['path'])[2] == PIXEL
    return result['path']


def login(port):
    code, headers, response = request(port, '/api/auth', 'POST', {'password': PASSWORD})
    assert code == 200, (code, response)
    assert 'HttpOnly' in headers['Set-Cookie']
    return headers['Set-Cookie'].split(';')[0]


@contextmanager
def server(image, label, volume=None, **env):
    name = 'localdepo-v3-test-' + label + '-' + uuid.uuid4().hex[:8]
    args = ['run', '--pull=never', '--rm', '-d', '--name', name, '-p', '127.0.0.1::3000', '-e', 'SCAN_CIDR=127.0.0.1/32']
    if volume:
        args.extend(['--mount', f'type=volume,source={volume},target=/data'])
    for key, value in env.items():
        args.extend(['-e', f'{key}={value}'])
    docker(*args, image)
    try:
        port = int(docker('port', name, '3000/tcp').rsplit(':', 1)[1])
        for _ in range(60):
            try:
                if request(port, '/api/auth')[0] == 200:
                    break
            except OSError:
                pass
            time.sleep(0.2)
        else:
            raise AssertionError(f'{label} did not become ready')
        yield port, name
    except BaseException:
        print(docker('logs', '--tail', '20', name, check=False), flush=True)
        raise
    finally:
        docker('stop', '-t', '3', name, check=False)


@contextmanager
def volume():
    name = 'localdepo-v3-test-' + uuid.uuid4().hex
    docker('volume', 'create', name)
    try:
        yield name
    finally:
        # Docker can release a stopped --rm container's mount asynchronously.
        for attempt in range(20):
            try:
                docker('volume', 'rm', name)
                break
            except subprocess.CalledProcessError:
                if attempt == 19:
                    raise
                time.sleep(0.1)


def legacy_upgrade(image, legacy):
    with volume() as original, volume() as copied:
        with server(legacy, 'legacy', original, ADMIN_PASSWORD=PASSWORD, SESSION_SECRET=SECRET) as (port, _):
            cookie = login(port)
            service = read_json(port, '/api/services', 'POST',
                                {'name': 'Legacy service', 'url': 'http://example.test:8096', 'bgOpacity': 64}, cookie)['service']
            grid = [{'i': service['id'], 'x': 2, 'y': 3, 'w': 4, 'h': 2}]
            read_json(port, '/api/layout', 'PUT',
                      {'layout': {'grid': grid}, 'view': {'mode': 'grid'}, 'ui': {'theme': 'dark'}}, cookie)
            stored_image = upload(port, cookie, status=200)
            old_background = read_json(port, '/api/settings', 'PUT',
                                       {'background': {'color': {'value': '#283640'},
                                                       'image': {'enabled': True, 'path': stored_image},
                                                       'effect': {'options': {'speed': 1.5}}}}, cookie)['background']
        docker('run', '--rm', '--network', 'none',
               '--mount', f'type=volume,source={original},target=/old,readonly',
               '--mount', f'type=volume,source={copied},target=/data',
               '--entrypoint', 'node', legacy, '-e',
               "require('node:fs').cpSync('/old', '/data', {recursive:true})")

        with server(image, 'upgrade', copied, ADMIN_PASSWORD=PASSWORD, SESSION_SECRET=SECRET) as (port, _):
            dashboard = read_json(port, '/api/dashboard', cookie=cookie)
            assert dashboard['access'] == {'mode': 'password', 'authed': True}
            config = dashboard['config']
            assert config['services'][0]['id'] == service['id']
            assert config['services'][0]['bgOpacity'] == 64
            assert config['layout']['grid'] == grid and config['view']['mode'] == 'grid'
            assert config['ui']['theme'] == 'dark' and config['background'] == old_background
            assert request(port, stored_image)[2] == PIXEL
            saved = read_json(port, '/api/preferences', 'PUT', {'theme': 'light'}, cookie)

        with server(image, 'restart', copied, ADMIN_PASSWORD='', SESSION_SECRET='unused') as (port, _):
            dashboard = read_json(port, '/api/dashboard')
            assert dashboard['access'] == {'mode': 'passwordless', 'authed': True}
            assert dashboard['config'] == saved and request(port, stored_image)[2] == PIXEL
            assert saved['ui']['theme'] == 'light'
            assert saved['layout']['grid'] == grid and saved['background'] == old_background
            assert saved['services'][0]['name'] == 'Legacy service'
        print('Copied 0.1.1 data survived upgrade and restart. The original session unlocked V3.', flush=True)


def assert_denied(port):
    for method, path in [('POST', 'services'), ('PUT', 'services/item'), ('DELETE', 'services/item'),
                         ('POST', 'layout'), ('PUT', 'layout'), ('PUT', 'preferences'), ('PUT', 'background'),
                         ('POST', 'upload'), ('POST', 'scan')]:
        assert request(port, '/api/' + path, method)[0] == 401, (method, path)


def exercise_api(port, name, fixture):
    assert read_json(port, '/api/auth') == {'mode': 'passwordless', 'authed': True}
    response = request(port, '/api/dashboard')
    revision = response[1]['ETag']
    first = read_json(port, '/api/services', 'POST', {'name': 'One', 'url': 'one.test:8096'})['services'][0]
    stale = request(port, '/api/preferences', 'PUT', {'theme': 'light'}, headers={'If-Match': revision})
    assert stale[0] == 412
    assert read_json(port, '/api/dashboard')['config']['ui']['theme'] == 'system'
    second = read_json(port, '/api/services', 'POST', {'name': 'Two', 'url': 'http://two.test'})['services'][1]
    result = read_json(port, '/api/services/' + first['id'], 'PUT', {'name': 'Updated', 'url': first['url']})
    assert result['services'][0]['name'] == 'Updated'

    for service in (first, second):
        read_json(port, '/api/layout', 'POST', {'action': 'pin', 'id': service['id']})
    result = read_json(port, '/api/layout', 'POST', {'action': 'earlier', 'id': second['id']})
    assert result['layout']['grid'][0]['i'] == second['id']
    result = read_json(port, '/api/layout', 'POST', {'action': 'move', 'id': second['id'], 'x': 0, 'y': 3})
    assert next(tile for tile in result['layout']['grid'] if tile['i'] == second['id'])['y'] == 3
    revision = request(port, '/api/dashboard')[1]['ETag']
    headers = {'If-Match': revision}
    grid = [{'i': first['id'], 'x': 1.25, 'y': 2, 'w': 3.75, 'h': 3.25},
            {'i': second['id'], 'x': 5, 'y': 2, 'w': 5, 'h': 2}]
    assert request(port, '/api/layout', 'PUT', {'grid': grid})[0] == 428
    partial = request(port, '/api/layout', 'PUT', {'grid': grid[:1]}, headers=headers)
    assert partial[0] == 400
    assert read_json(port, '/api/dashboard')['config'] == result
    updated = read_json(port, '/api/layout', 'PUT', {'grid': grid}, headers=headers)
    assert updated['layout']['grid'] == grid
    assert request(port, '/api/layout', 'PUT', result['layout'], headers=headers)[0] == 412
    assert read_json(port, '/api/dashboard')['config'] == updated
    image_path = upload(port)
    result = read_json(port, '/api/background', 'PUT',
                       {'image': {'enabled': True, 'path': image_path}, 'overlay': {'dim': 0.42}})
    assert result['background']['image']['path'] == image_path
    assert result['background']['overlay']['dim'] == 0.42
    effect = {'enabled': True, 'type': 'starfield', 'options': {'trails': 1.6, 'nebula': 0.75}}
    read_json(port, '/api/background', 'PUT', {'effect': effect})
    assert read_json(port, '/api/dashboard')['config']['background']['effect'] == effect
    assert request(port, '/api/scan', 'POST', headers={'Sec-Fetch-Site': 'cross-site'})[0] == 403
    assert request(port, '/api/services', 'POST', {'name': 'Bad', 'url': 'javascript://bad'})[0] == 400

    if fixture:
        # The fixture shares only the app's test network namespace and listens on its loopback.
        fixture_name = name + '-fixture'
        docker('run', '--pull=never', '--rm', '-d', '--name', fixture_name,
               '--network', 'container:' + name, '--entrypoint', 'node', fixture, '-e',
               "require('node:http').createServer((_,r)=>r.end('Jellyfin fixture')).listen(8096,'127.0.0.1')")
        try:
            for _ in range(25):
                result = read_json(port, '/api/scan', 'POST')
                if result['found']:
                    break
                time.sleep(0.2)
            assert result['added'] == 1
            assert read_json(port, '/api/scan', 'POST')['added'] == 0
            discovered = next(service for service in result['config']['services'] if service['source'] == 'discovered')
            assert discovered['id'] == 'jellyfin-127.0.0.1-8096'
            read_json(port, '/api/services/' + discovered['id'], 'DELETE')
            assert read_json(port, '/api/scan', 'POST')['added'] == 0
        finally:
            docker('stop', '-t', '2', fixture_name, check=False)
    else:
        read_json(port, '/api/scan', 'POST')
    result = read_json(port, '/api/services/' + first['id'], 'DELETE')
    assert all(tile['i'] != first['id'] for tile in result['layout']['grid'])
    print('Production HTTP checks passed for writes, uploads, layouts, appearance and discovery', flush=True)


def browser(container, mode):
    subprocess.run([
        'docker', 'run', '--rm', '--init', '--pull=never', '--shm-size=512m',
        '--network', 'container:' + container, '-e', 'TEST_ADMIN_PASSWORD',
        'localdepo-v3-browsers:local', mode,
    ], check=True, timeout=120, env={**os.environ, 'TEST_ADMIN_PASSWORD': PASSWORD})


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--image', default='localdepo-v3:local')
    parser.add_argument('--legacy', help='A locally available 0.1.1 image reference for upgrade and discovery fixtures')
    parser.add_argument('--browser', action='store_true', help='also run Firefox, Chromium and mobile WebKit tests in Docker')
    args = parser.parse_args()
    if args.browser:
        subprocess.run([
            'docker', 'build', '-f', str(TEST_DIR / 'Containerfile'),
            '-t', 'localdepo-v3-browsers:local', str(TEST_DIR),
        ], check=True, timeout=300)

    if args.legacy:
        legacy_upgrade(args.image, args.legacy)
    with server(args.image, 'api') as (port, name):
        exercise_api(port, name, args.legacy)
    with server(args.image, 'protected', ADMIN_PASSWORD=PASSWORD, SESSION_SECRET=SECRET) as (port, container):
        assert_denied(port)
        assert read_json(port, '/api/auth', cookie=login(port))['authed']
        html = request(port, '/')[2].decode()
        scripts = re.findall(r'src="(/assets/[^"]+\.js)"', html)
        assert scripts, 'Expected built Vue JavaScript'
        for path in ('/', *scripts, '/api/dashboard', '/api/auth'):
            code, _, body = request(port, path)
            assert code == 200 and PASSWORD.encode() not in body and SECRET.encode() not in body, path
        if args.browser:
            browser(container, 'desktop')
    with server(args.image, 'bad-password', ADMIN_PASSWORD=' ', SESSION_SECRET=SECRET) as (port, _):
        assert_denied(port)
        assert read_json(port, '/api/auth') == {'mode': 'invalid', 'authed': False}
    with server(args.image, 'invalid', ADMIN_PASSWORD=PASSWORD, SESSION_SECRET='short') as (port, container):
        assert_denied(port)
        assert read_json(port, '/api/auth') == {'mode': 'invalid', 'authed': False}
        assert request(port, '/api/auth', 'POST', {'password': PASSWORD})[0] == 401
        if args.browser:
            browser(container, 'invalid')
    if args.browser:
        for mode in ('keyboard', 'touch-resize', 'mobile'):
            with server(args.image, mode, ADMIN_PASSWORD='') as (_, container):
                browser(container, mode)
    print('All requested production integration checks passed')


if __name__ == '__main__':
    main()
