import html
import json
import os
import re
import smtplib
import socket
import ssl
import subprocess
import tarfile
import tempfile
import threading
import time
import urllib.request
from http.server import BaseHTTPRequestHandler, HTTPServer
from os.path import dirname, join

import pytest
import requests
from syncloudlib.integration.hosts import add_host_alias
from syncloudlib.integration.ssh import run_ssh, run_scp

import smtp
import api
import stun
from device import Device

DIR = dirname(__file__)


@pytest.fixture(scope="session", autouse=True)
def server_logs(request, device_host, artifact_dir):
    def teardown():
        for container in ['redirect-api', 'redirect-www', 'redirect-stun', 'caddy']:
            run_ssh(device_host, 'docker logs {0} > /tmp/{0}.log 2>&1'.format(container), throw=False)
            run_scp('root@{0}:/tmp/{1}.log {2}'.format(device_host, container, artifact_dir), throw=False)
    request.addfinalizer(teardown)


def get_domain(update_token, domain):
    response = requests.get('https://api.{0}/domain/get'.format(domain),
                            params={'token': update_token}, verify=False)
    assert response.status_code == 200
    assert response.text is not None
    response_data = json.loads(response.text)
    return response_data['data']


def test_unauthenticated(domain):
    response = requests.get('https://www.{0}/api/user'.format(domain), allow_redirects=False, verify=False)
    assert response.headers['Content-Type'] == 'application/json'
    assert response.status_code == 401, response.text


def test_user_create_special_symbols_in_password(domain):
    email = 'symbols_in_password@mail.com'
    response = requests.post('https://www.{0}/api/user/create'.format(domain),
                             json={'email': email, 'password': r'pass12& ^%"'},
                             verify=False)
    assert response.status_code == 200, response.text
    assert smtp.wait_for_token() is not None, 'no activation email arrived'
    smtp.clear()


def create_user(domain, email, password, artifact_dir):
    smtp.clear()
    response = requests.post('https://www.{0}/api/user/create'.format(domain),
                             json={'email': email, 'password': password}, verify=False)
    assert response.status_code == 200, response.text

    activate_user(domain, artifact_dir)
    response = requests.get('https://api.{0}/user/get'.format(domain),
                            params={'email': email, 'password': password},
                            verify=False)
    assert response.status_code == 200, response.text

    response_data = json.loads(response.text)
    user_data = response_data['data']
    update_token = user_data["update_token"]

    return update_token


def test_create_user_api_for_mobile_app(domain, artifact_dir):
    email = 'mobile_create_user@syncloud.test'
    password = 'pass123456'
    response = requests.post('https://api.{0}/user/create'.format(domain),
                             data={'email': email, 'password': password}, verify=False)
    assert response.status_code == 200, response.text

    activate_user(domain, artifact_dir)

    response = requests.get('https://api.{0}/user/get'.format(domain),
                            params={'email': email, 'password': password},
                            verify=False)
    assert response.status_code == 200, response.text


def test_create_user_api_for_mobile_app_v2(domain, artifact_dir):
    email = 'mobile_create_user_v2@syncloud.test'
    password = 'pass123456'
    response = requests.post('https://api.{0}/user/create_v2'.format(domain),
                             json={'email': email, 'password': password}, verify=False)
    assert response.status_code == 200, response.text

    activate_user(domain, artifact_dir)

    response = requests.get('https://api.{0}/user/get'.format(domain),
                            params={'email': email, 'password': password},
                            verify=False)
    assert response.status_code == 200, response.text


def activate_user(domain, artifact_dir):
    activate_token = smtp.wait_for_token(artifact_dir)
    assert activate_token is not None, 'no activation email arrived'
    response = requests.post('https://www.{0}/api/user/activate'.format(domain),
                             json={'token': activate_token},
                             verify=False)
    assert response.status_code == 200, (response.text, activate_token)
    smtp.clear()


def test_user_create_success(domain, artifact_dir):
    create_user(domain, 'test@syncloud.test', 'pass123456', artifact_dir)


def test_user_create_existing_case_difference(domain, artifact_dir):
    email1 = 'case_test@syncloud.test'
    email2 = 'Case_test@syncloud.test'
    create_user(domain, email1, 'pass123456', artifact_dir)
    response = requests.post('https://www.{0}/api/user/create'.format(domain),
                             json={'email': email2, 'password': 'pass123456'}, verify=False)
    assert response.status_code == 400, response.text
    assert "already registered" in response.text, response.text


def test_user_activation_expired_signup_starts_over(domain, artifact_dir):
    email = 'activation_expired@syncloud.test'
    smtp.clear()
    response = requests.post('https://www.{0}/api/user/create'.format(domain),
                             json={'email': email, 'password': 'pass123456'}, verify=False)
    assert response.status_code == 200, response.text
    old_token = smtp.wait_for_token(artifact_dir)
    assert old_token is not None, 'no activation email arrived'
    smtp.clear()

    response = requests.post('https://www.{0}/api/user/create'.format(domain),
                             json={'email': email, 'password': 'pass123456'}, verify=False)
    assert response.status_code == 400, response.text
    assert "already registered" in response.text, response.text

    time.sleep(50)

    response = requests.post('https://www.{0}/api/user/activate'.format(domain),
                             json={'token': old_token}, verify=False)
    assert response.status_code == 400, response.text
    assert "expired" in response.text, response.text

    new_password = 'new_pass123456'
    response = requests.post('https://www.{0}/api/user/create'.format(domain),
                             json={'email': email, 'password': new_password}, verify=False)
    assert response.status_code == 200, response.text
    new_token = smtp.wait_for_token(artifact_dir)
    assert new_token is not None, 'no activation email arrived after signing up again'
    assert new_token != old_token
    smtp.clear()

    response = requests.post('https://www.{0}/api/user/activate'.format(domain),
                             json={'token': new_token}, verify=False)
    assert response.status_code == 200, (response.text, new_token)

    response = requests.get('https://api.{0}/user/get'.format(domain),
                            params={'email': email, 'password': new_password},
                            verify=False)
    assert response.status_code == 200, response.text


def test_get_user_data(domain, artifact_dir):
    email = 'test-get-user-data@syncloud.test'
    password = 'pass123456'
    user_token = create_user(domain, email, password, artifact_dir)

    user_domain = "test-get-user-data"
    update_token = api.domain_acquire(domain, '{}.{}'.format(user_domain, domain), email, password)

    update_data = {
        'token': update_token,
        'ip': '192.192.1.1',
        'web_protocol': 'http',
        'web_local_port': 80,
        'web_port': 10000
    }

    response = requests.post('https://api.{0}/domain/update'.format(domain),
                             json=update_data,
                             verify=False)
    assert response.status_code == 200, response.text

    response_data = json.loads(response.text)
    assert response_data['success'], response.text

    response = requests.get('https://api.{0}/user/get'.format(domain),
                            params={'email': email, 'password': password},
                            verify=False)

    response_data = json.loads(response.text)
    user_data = response_data['data']

    expected = {
        'active': True,
        'email': email,
        'unsubscribed': False,
        'update_token': user_token,
        'timestamp': user_data["timestamp"],
        'domains': [{
            'user_domain': user_domain,
            'web_local_port': 80,
            'web_port': 10000,
            'web_protocol': 'http',
            'ip': '192.192.1.1',
            'map_local_address': False,
            'device_mac_address': '00:00:00:00:00:00',
            'device_name': 'some-device',
            'device_title': 'Some Device',
            'last_update': user_data["domains"][0]["last_update"],
            'update_token': update_token,
            'name': 'test-get-user-data.syncloud.test'
        }]
    }

    assert expected == user_data


def test_domain_update_dkim_key_2048(domain, artifact_dir):
    email = 'test-dkim-2048@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)
    update_token = api.domain_acquire(domain, 'test-dkim-2048.{}'.format(domain), email, password)
    dkim_key = 'MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA' + 'A' * 348
    response = requests.post('https://api.{0}/domain/update'.format(domain),
                             json={
                                 'token': update_token,
                                 'ip': '192.192.1.1',
                                 'web_protocol': 'https',
                                 'web_local_port': 443,
                                 'web_port': 443,
                                 'dkim_key': dkim_key
                             },
                             verify=False)
    assert response.status_code == 200, response.text
    assert json.loads(response.text)['success'], response.text


def test_domain_update_os_upgrade(domain, device, artifact_dir):
    email = 'test-os-upgrade@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)
    name = 'test-os-upgrade.{}'.format(domain)
    update_token = api.domain_acquire(domain, name, email, password)
    update = {
        'token': update_token,
        'ip': '192.192.1.1',
        'web_protocol': 'https',
        'web_local_port': 443,
        'web_port': 443,
        'os': 'buster',
        'kernel': '4.19.0-8-amd64'
    }

    response = requests.post('https://api.{0}/domain/update'.format(domain), json=update, verify=False)
    assert response.status_code == 200, response.text
    assert 'os_upgrade_target' not in json.loads(response.text)['data'], response.text
    assert get_domain(update_token, domain)['os'] == 'buster'
    assert get_domain(update_token, domain)['kernel'] == '4.19.0-8-amd64'
    assert 'os_upgrade_status' not in get_domain(update_token, domain)

    status_update = dict(update, os_upgrade_status='waiting for snapd 678, installed 671')
    response = requests.post('https://api.{0}/domain/update'.format(domain), json=status_update, verify=False)
    assert response.status_code == 200, response.text
    assert get_domain(update_token, domain)['os_upgrade_status'] == 'waiting for snapd 678, installed 671'
    response = requests.post('https://api.{0}/domain/update'.format(domain), json=update, verify=False)
    assert response.status_code == 200, response.text
    assert get_domain(update_token, domain)['os_upgrade_status'] == 'waiting for snapd 678, installed 671'

    device.run_ssh('/var/www/redirect/current/bin/redirectdb os-upgrade redirect bookworm {0}'.format(name))
    response = requests.post('https://api.{0}/domain/update'.format(domain), json=update, verify=False)
    assert json.loads(response.text)['data']['os_upgrade_target'] == 'bookworm', response.text

    output = device.run_ssh('/var/www/redirect/current/bin/redirectdb os-upgrade redirect Bookworm {0} 2>&1'.format(name), throw=False)
    assert 'invalid release' in output, output
    response = requests.post('https://api.{0}/domain/update'.format(domain), json=update, verify=False)
    assert json.loads(response.text)['data']['os_upgrade_target'] == 'bookworm', response.text

    device.run_ssh('/var/www/redirect/current/bin/redirectdb os-upgrade redirect off {0}'.format(name))
    response = requests.post('https://api.{0}/domain/update'.format(domain), json=update, verify=False)
    assert 'os_upgrade_target' not in json.loads(response.text)['data'], response.text


def test_get_user_no_domains(domain, artifact_dir):
    email = 'test_get_user_no_domains@syncloud.test'
    password = 'pass123456'
    user_token = create_user(domain, email, password, artifact_dir)

    response = requests.get('https://api.{0}/user/get'.format(domain),
                            params={'email': email, 'password': password},
                            verify=False)

    response_data = json.loads(response.text)
    user_data = response_data['data']

    expected = {
        'active': True,
        'email': email,
        'unsubscribed': False,
        'update_token': user_token,
        'timestamp': user_data["timestamp"],
        'domains': []
    }

    assert expected == user_data


def test_free_domain_availability(domain, artifact_dir):
    email = 'test-domain-availability@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)

    full_domain = 'domain-availability.syncloud.test'
    request = {
        'domain': full_domain,
        'email': email,
        'password': password,
    }

    response = requests.post('https://api.{0}/domain/availability'.format(domain),
                             json=request,
                             verify=False)
    assert response.status_code == 200, response.text

    user_domain = 'domain-availability'
    api.domain_acquire(domain, '{}.{}'.format(user_domain, domain), email, password)

    response = requests.post('https://api.{0}/domain/availability'.format(domain),
                             json=request,
                             verify=False)
    assert response.status_code == 200, response.text

    email = 'test_domain_availability_other@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)
    request = {
        'domain': full_domain,
        'email': email,
        'password': password,
    }
    response = requests.post('https://api.{0}/domain/availability'.format(domain),
                             json=request,
                             verify=False)
    assert response.status_code == 400, response.text


def test_user_change_password(domain, artifact_dir):
    email = 'test_user_change_password@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)
    session = requests.Session()
    response = session.post('https://www.{0}/api/user/login'.format(domain),
                            json={'email': email, 'password': password}, verify=False)
    assert response.status_code == 200, response.text

    response = session.post('https://www.{0}/api/user/password'.format(domain),
                            json={'current_password': 'wrong_password', 'password': 'new_pass123456'}, verify=False)
    assert response.status_code == 400, response.text
    assert 'current_password' in response.text, response.text

    response = session.post('https://www.{0}/api/user/password'.format(domain),
                            json={'current_password': password, 'password': 'new_pass123456'}, verify=False)
    assert response.status_code == 200, response.text
    assert smtp.wait_for_body('password of your Syncloud account was just changed', artifact_dir) is not None
    smtp.clear()

    response = requests.get('https://api.{0}/user/get'.format(domain),
                            params={'email': email, 'password': password}, verify=False)
    assert response.status_code != 200, response.text
    response = requests.get('https://api.{0}/user/get'.format(domain),
                            params={'email': email, 'password': 'new_pass123456'}, verify=False)
    assert response.status_code == 200, response.text


def test_user_change_password_requires_session(domain):
    response = requests.post('https://www.{0}/api/user/password'.format(domain),
                             json={'current_password': 'a', 'password': 'new_pass123456'}, verify=False)
    assert response.status_code == 401, response.text


def test_user_change_email(domain, artifact_dir):
    email = 'test_user_change_email@syncloud.test'
    new_email = 'test_user_change_email_new@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)
    create_user(domain, 'test_user_change_email_taken@syncloud.test', password, artifact_dir)
    session = requests.Session()
    response = session.post('https://www.{0}/api/user/login'.format(domain),
                            json={'email': email, 'password': password}, verify=False)
    assert response.status_code == 200, response.text

    response = session.post('https://www.{0}/api/user/email'.format(domain),
                            json={'current_password': 'wrong_password', 'email': new_email}, verify=False)
    assert response.status_code == 400, response.text
    assert 'current_password' in response.text, response.text

    response = session.post('https://www.{0}/api/user/email'.format(domain),
                            json={'current_password': password, 'email': 'test_user_change_email_taken@syncloud.test'},
                            verify=False)
    assert response.status_code == 400, response.text
    assert 'already registered' in response.text, response.text

    smtp.clear()
    response = session.post('https://www.{0}/api/user/email'.format(domain),
                            json={'current_password': password, 'email': new_email}, verify=False)
    assert response.status_code == 200, response.text
    token = smtp.wait_for_token(artifact_dir)
    assert token is not None
    smtp.clear()

    response = session.get('https://www.{0}/api/user/email'.format(domain), verify=False)
    assert response.status_code == 200, response.text
    assert json.loads(response.text)['data']['pending_email'] == new_email

    response = requests.post('https://www.{0}/api/user/email/confirm'.format(domain),
                             json={'token': token}, verify=False)
    assert response.status_code == 200, response.text
    assert smtp.wait_for_body('was just changed to {0}'.format(new_email), artifact_dir) is not None
    smtp.clear()

    response = requests.post('https://www.{0}/api/user/email/confirm'.format(domain),
                             json={'token': token}, verify=False)
    assert response.status_code == 400, response.text

    response = session.get('https://www.{0}/api/user'.format(domain), verify=False)
    assert response.status_code == 200, response.text
    assert json.loads(response.text)['data']['email'] == new_email

    response = requests.get('https://api.{0}/user/get'.format(domain),
                            params={'email': email, 'password': password}, verify=False)
    assert response.status_code != 200, response.text
    response = requests.get('https://api.{0}/user/get'.format(domain),
                            params={'email': new_email, 'password': password}, verify=False)
    assert response.status_code == 200, response.text


def test_user_change_email_cancel(domain, artifact_dir):
    email = 'test_user_change_email_cancel@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)
    session = requests.Session()
    response = session.post('https://www.{0}/api/user/login'.format(domain),
                            json={'email': email, 'password': password}, verify=False)
    assert response.status_code == 200, response.text

    response = session.post('https://www.{0}/api/user/email'.format(domain),
                            json={'current_password': password, 'email': 'test_user_change_email_cancel_new@syncloud.test'},
                            verify=False)
    assert response.status_code == 200, response.text
    token = smtp.wait_for_token(artifact_dir)
    assert token is not None
    smtp.clear()

    response = session.delete('https://www.{0}/api/user/email'.format(domain), verify=False)
    assert response.status_code == 200, response.text
    response = session.get('https://www.{0}/api/user/email'.format(domain), verify=False)
    assert json.loads(response.text)['data']['pending_email'] is None

    response = requests.post('https://www.{0}/api/user/email/confirm'.format(domain),
                             json={'token': token}, verify=False)
    assert response.status_code == 400, response.text


def test_user_change_email_requires_session(domain):
    response = requests.post('https://www.{0}/api/user/email'.format(domain),
                             json={'current_password': 'a', 'email': 'a@syncloud.test'}, verify=False)
    assert response.status_code == 401, response.text


def test_user_reset_password_sent_mail(domain, artifact_dir):
    email = 'test_user_reset_password_sent_mail@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)

    response = requests.post('https://www.{0}/api/user/reset_password'.format(domain),
                             json={'email': email}, verify=False)
    assert response.status_code == 200, response.text

    token = smtp.wait_for_token()
    assert token is not None, 'Server should send email with link to reset password'
    smtp.clear()
    assert token is not None


def test_user_reset_password_set_new(domain, artifact_dir):
    email = 'test_user_reset_password_set_new@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)

    requests.post('https://www.{0}/api/user/reset_password'.format(domain), json={'email': email},
                  verify=False)
    token = smtp.wait_for_token(artifact_dir)
    assert token is not None, 'Server should send email with link to reset password'

    smtp.clear()

    new_password = 'new_password'
    response = requests.post('https://www.{0}/api/user/set_password'.format(domain),
                             json={'token': token, 'password': new_password},
                             verify=False)
    assert response.status_code == 200, (response.text, token)

    assert len(smtp.emails(artifact_dir)) > 0, 'Server should send email when setting new password'

    response = requests.get('https://api.{0}/user/get'.format(domain),
                            params={'email': email, 'password': new_password},
                            verify=False)
    assert response.status_code == 200, response.text
    smtp.clear()


def test_user_reset_password_set_with_old_token(domain, artifact_dir):
    email = 'test_user_reset_password_set_with_old_token@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)

    requests.post('https://www.{0}/api/user/reset_password'.format(domain), json={'email': email},
                  verify=False)
    token_old = smtp.wait_for_token()
    assert token_old is not None

    smtp.clear()

    requests.post('https://www.{0}/api/user/reset_password'.format(domain), json={'email': email},
                  verify=False)
    token = smtp.wait_for_token()
    assert token is not None
    smtp.clear()

    new_password = 'new_password'
    response = requests.post('https://www.{0}/api/user/set_password'.format(domain),
                             json={'token': token_old, 'password': new_password},
                             verify=False)
    assert response.status_code == 400, response.text
    smtp.clear()


def test_user_reset_password_set_twice(domain, artifact_dir):
    email = 'test_user_reset_password_set_twice@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)

    requests.post('https://www.{0}/api/user/reset_password'.format(domain), json={'email': email},
                  verify=False)
    token = smtp.wait_for_token()
    assert token is not None
    smtp.clear()

    new_password = 'new_password'
    response = requests.post('https://www.{0}/api/user/set_password'.format(domain),
                             json={'token': token, 'password': new_password},
                             verify=False)
    assert response.status_code == 200, response.text

    new_password = 'new_password2'
    response = requests.post('https://www.{0}/api/user/set_password'.format(domain),
                             json={'token': token, 'password': new_password},
                             verify=False)
    assert response.status_code == 400, response.text
    smtp.clear()


def test_domain_new(domain, artifact_dir):
    email = 'test_domain_new@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)

    user_domain = "test-domain-new"
    acquire_data = dict(
        user_domain=user_domain,
        device_mac_address='00:00:00:00:00:00',
        device_name='my-super-board',
        device_title='My Super Board',
        email=email,
        password=password)
    response = requests.post('https://api.{0}/domain/acquire'.format(domain), data=acquire_data,
                             verify=False)

    assert response.status_code == 200
    domain_data = json.loads(response.text)

    update_token = domain_data['update_token']
    assert update_token is not None

    expected_data = {
        'update_token': update_token,
        'user_domain': user_domain,
        'device_mac_address': '00:00:00:00:00:00',
        'device_name': 'my-super-board',
        'map_local_address': False,
        'device_title': 'My Super Board',
        'name': 'test-domain-new.syncloud.test'
    }

    data = get_domain(update_token, domain)
    data.pop('last_update', None)
    assert expected_data == data


def test_domain_new_v2(domain, artifact_dir):
    email = 'test_domain_new_v2@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)

    request_domain = "test-domain-new-v2.syncloud.test"
    acquire_data = dict(
        domain=request_domain,
        device_mac_address='00:00:00:00:00:00',
        device_name='my-super-board',
        device_title='My Super Board',
        email=email,
        password=password)
    response = requests.post('https://api.{0}/domain/acquire_v2'.format(domain), json=acquire_data,
                             verify=False)

    assert response.status_code == 200
    domain_data = json.loads(response.text)['data']

    update_token = domain_data['update_token']
    assert update_token is not None

    expected_data = {
        'update_token': update_token,
        'user_domain': 'test-domain-new-v2',
        'device_mac_address': '00:00:00:00:00:00',
        'device_name': 'my-super-board',
        'device_title': 'My Super Board',
        'map_local_address': False,
        'name': request_domain
    }

    data = get_domain(update_token, domain)
    data.pop('last_update', None)
    assert expected_data == data

def test_domain_lower_case(domain, artifact_dir):
    email = 'test_domain_lower_case@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)

    request_domain = "test-domain-LOWER-case.syncloud.test"
    acquire_data = dict(
        domain=request_domain,
        device_mac_address='00:00:00:00:00:00',
        device_name='my-super-board',
        device_title='My Super Board',
        email=email,
        password=password)
    response = requests.post('https://api.{0}/domain/acquire_v2'.format(domain), json=acquire_data,
                             verify=False)

    assert response.status_code == 200
    domain_data = json.loads(response.text)['data']

    update_token = domain_data['update_token']
    assert update_token is not None

    expected_data = {
        'update_token': update_token,
        'user_domain': 'test-domain-lower-case',
        'device_mac_address': '00:00:00:00:00:00',
        'device_name': 'my-super-board',
        'device_title': 'My Super Board',
        'map_local_address': False,
        'name': 'test-domain-lower-case.syncloud.test'
    }

    data = get_domain(update_token, domain)
    data.pop('last_update', None)
    assert expected_data == data


def test_domain_existing(domain, artifact_dir):
    email_1 = 'test_domain_existing_@syncloud.test'
    password_1 = 'pass123456_'
    create_user(domain, email_1, password_1, artifact_dir)

    user_domain = "test-domain-existing"
    acquire_data = dict(
        user_domain=user_domain,
        device_mac_address='00:00:00:00:00:00',
        device_name='my-super-board',
        device_title='My Super Board',
        email=email_1,
        password=password_1)
    response = requests.post('https://api.{0}/domain/acquire'.format(domain), data=acquire_data,
                             verify=False)
    domain_data = json.loads(response.text)
    update_token = domain_data['update_token']

    email_2 = 'test_domain_existing@syncloud.test'
    password_2 = 'pass123456'
    create_user(domain, email_2, password_2, artifact_dir)
    acquire_data = dict(
        user_domain=user_domain,
        device_mac_address='00:00:00:00:00:11',
        device_name='other-board',
        device_title='Other Board',
        email=email_2,
        password=password_2)
    response = requests.post('https://api.{0}/domain/acquire'.format(domain), data=acquire_data,
                             verify=False)

    assert response.status_code == 400

    expected_data = {
        'update_token': update_token,
        'user_domain': user_domain,
        'device_mac_address': '00:00:00:00:00:00',
        'device_name': 'my-super-board',
        'device_title': 'My Super Board',
        'map_local_address': False,
        'name': 'test-domain-existing.syncloud.test'
    }

    data = get_domain(update_token, domain)
    data.pop('last_update', None)
    assert expected_data == data


def test_domain_twice(domain, artifact_dir):
    email = 'test_domain_twice@syncloud.test'
    password = 'pass123456_'
    create_user(domain, email, password, artifact_dir)

    user_domain = "test-domain-twice"
    acquire_data = dict(
        user_domain=user_domain,
        device_mac_address='00:00:00:00:00:00',
        device_name='my-super-board',
        device_title='My Super Board',
        email=email,
        password=password)
    response = requests.post('https://api.{0}/domain/acquire'.format(domain), data=acquire_data,
                             verify=False)
    domain_data = json.loads(response.text)
    update_token1 = domain_data['update_token']

    acquire_data = dict(
        user_domain=user_domain,
        device_mac_address='00:00:00:00:00:11',
        device_name='my-super-board-2',
        device_title='My Super Board 2',
        email=email,
        password=password)
    response = requests.post('https://api.{0}/domain/acquire'.format(domain), data=acquire_data,
                             verify=False)
    assert response.status_code == 200
    domain_data = json.loads(response.text)
    update_token2 = domain_data['update_token']

    assert update_token1 != update_token2

    expected_data = {
        'user_domain': user_domain,
        'update_token': update_token2,
        'device_mac_address': '00:00:00:00:00:11',
        'device_name': 'my-super-board-2',
        'device_title': 'My Super Board 2',
        'map_local_address': False,
        'name': 'test-domain-twice.syncloud.test'
    }

    data = get_domain(update_token2, domain)
    data.pop('last_update', None)
    assert expected_data == data


def test_domain_wrong_mac_address_format(domain, artifact_dir):
    email = 'test_domain_wrong_mac_address_format@syncloud.test'
    password = 'pass123456_'
    create_user(domain, email, password, artifact_dir)

    user_domain = "test-domain-wrong-mac-address-format"
    acquire_data = {
        'user_domain': user_domain,
        'device_mac_address': 'wrong_format',
        'device_name': 'my-super-board',
        'device_title': 'My Super Board',
        'email': email,
        'password': password
    }
    response = requests.post('https://api.{0}/domain/acquire'.format(domain), data=acquire_data,
                             verify=False)

    assert response.status_code == 400


def test_domain_update_date(domain, artifact_dir):
    email = 'test_domain_update_date@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)

    user_domain = "test-domain-update-date"
    update_token = api.domain_acquire(domain, '{}.{}'.format(user_domain, domain), email, password)
    api.domain_update(domain, update_token, '127.0.0.1')
    domain_info = get_domain(update_token, domain)
    last_updated1 = domain_info['last_update']
    time.sleep(1)
    api.domain_update(domain, update_token, '127.0.0.1')
    domain_info = get_domain(update_token, domain)
    last_updated2 = domain_info['last_update']

    assert last_updated2 > last_updated1


def test_domain_update_wrong_token(domain):
    update_token = 'test_domain_update_wrong_token'
    response = api.domain_update(domain, update_token, '127.0.0.1')
    assert response.status_code == 400, response.text


def test_domain_update_ip_changed(domain, artifact_dir):
    email = 'test_domain_update_ip_changed@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)
    user_domain = "test-domain-update-ip-changed"
    update_token = api.domain_acquire(domain, '{}.{}'.format(user_domain, domain), email, password)
    response = api.domain_update(domain, update_token, '127.0.0.1')
    assert response.status_code == 200
    response = api.domain_update(domain, update_token, '127.0.0.2')
    assert response.status_code == 200

    expected_data = {
        'update_token': update_token,
        'ip': '127.0.0.2',
        'user_domain': user_domain,
        'device_mac_address': '00:00:00:00:00:00',
        'device_name': 'some-device',
        'device_title': 'Some Device',
        'web_local_port': 80,
        'web_port': 10001,
        'web_protocol': 'https',
        'map_local_address': False,
        'name': 'test-domain-update-ip-changed.syncloud.test',
        'platform_version': '1'
    }

    domain_data = get_domain(update_token, domain)
    domain_data.pop('last_update', None)
    assert expected_data == domain_data


def test_domain_update_platform_version(domain, artifact_dir):
    email = 'test_domain_update_platform_version@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)
    user_domain = "test-domain-update-platform-version"

    update_token = api.domain_acquire(domain, '{}.{}'.format(user_domain, domain), email, password)
    response = api.domain_update(domain, update_token, '127.0.0.1', '366')
    assert response.status_code == 200

    expected_data = {
        'update_token': update_token,
        'platform_version': '366',
        'device_mac_address': '00:00:00:00:00:00',
        'device_name': 'some-device',
        'device_title': 'Some Device',
        'ip': '127.0.0.1',
        'user_domain': 'test-domain-update-platform-version',
        'web_local_port': 80,
        'web_port': 10001,
        'web_protocol': 'https',
        'map_local_address': False,
        'name': 'test-domain-update-platform-version.syncloud.test'
    }
    domain_data = get_domain(update_token, domain)
    domain_data.pop('last_update', None)
    assert expected_data == domain_data


def test_domain_update_local_ip_changed(domain, artifact_dir):
    email = 'test_domain_update_local_ip_changed@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)
    user_domain = "test-domain-update-local-ip-changed"

    update_token = api.domain_acquire(domain, '{}.{}'.format(user_domain, domain), email, password)

    update_data = {
        'token': update_token,
        'ip': '127.0.0.1',
        'local_ip': '192.168.1.5',
        'web_protocol': 'http',
        'web_port': 10001,
        'web_local_port': 80,
    }

    response = requests.post('https://api.{0}/domain/update'.format(domain), json=update_data,
                             verify=False)
    assert response.status_code == 200

    update_data = {
        'token': update_token,
        'ip': '127.0.0.2',
        'local_ip': '192.168.1.6',
        'web_protocol': 'http',
        'web_port': 10001,
        'web_local_port': 80,
    }

    response = requests.post('https://api.{0}/domain/update'.format(domain), json=update_data,
                             verify=False)

    assert response.status_code == 200

    expected_data = {
        'update_token': update_token,
        'ip': '127.0.0.2',
        'local_ip': '192.168.1.6',
        'user_domain': user_domain,
        'device_mac_address': '00:00:00:00:00:00',
        'device_name': 'some-device',
        'device_title': 'Some Device',
        'web_local_port': 80,
        'web_port': 10001,
        'web_protocol': 'http',
        'map_local_address': False,
        'name': 'test-domain-update-local-ip-changed.syncloud.test'
    }
    domain_data = get_domain(update_token, domain)
    domain_data.pop('last_update', None)
    assert expected_data == domain_data


def test_domain_update_server_side_client_ip(domain, artifact_dir):
    email = 'test_domain_update_server_side_client_ip@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)
    user_domain = "test-domain-update-server-side-client-ip"

    update_token = api.domain_acquire(domain, '{}.{}'.format(user_domain, domain), email, password)

    update_data = {
        'token': update_token,
        'web_protocol': 'http',
        'web_port': 10001,
        'web_local_port': 80,
    }

    response = requests.post('https://api.{0}/domain/update'.format(domain),
                             json=update_data,
                             verify=False)
    assert response.status_code == 200, response.text

    expected_data = {
        'update_token': update_token,
        'user_domain': user_domain,
        'web_protocol': 'http',
        'web_port': 10001,
        'web_local_port': 80,
        'device_mac_address': '00:00:00:00:00:00',
        'device_name': 'some-device',
        'device_title': 'Some Device',
        'map_local_address': False,
        'name': 'test-domain-update-server-side-client-ip.syncloud.test'
    }

    domain_data = get_domain(update_token, domain)
    domain_data.pop('last_update', None)
    domain_data.pop('ip', None)
    assert expected_data == domain_data


def test_domain_update_map_local_address(domain, artifact_dir):
    email = 'test_domain_update_map_local_address@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)

    user_domain = "test-domain-update-map-local-address"
    update_token = api.domain_acquire(domain, '{}.{}'.format(user_domain, domain), email, password)

    update_data = {
        'token': update_token,
        'ip': '108.108.108.108',
        'local_ip': '192.168.1.2',
        'map_local_address': True,
        'web_protocol': 'http',
        'web_port': 10001,
        'web_local_port': 80
    }

    response = requests.post('https://api.{0}/domain/update'.format(domain), json=update_data,
                             verify=False)
    assert response.status_code == 200

    expected_data = {
        'update_token': update_token,
        'ip': '108.108.108.108',
        'local_ip': '192.168.1.2',
        'map_local_address': True,
        'user_domain': user_domain,
        'device_mac_address': '00:00:00:00:00:00',
        'device_name': 'some-device',
        'device_title': 'Some Device',
        'web_protocol': 'http',
        'web_port': 10001,
        'web_local_port': 80,
        'name': 'test-domain-update-map-local-address.syncloud.test'
    }

    domain_data = get_domain(update_token, domain)
    domain_data.pop('last_update', None)
    assert expected_data == domain_data


def test_status(domain):
    response = requests.get('https://api.{0}/status'.format(domain), verify=False)
    assert response.status_code == 200
    assert 'OK' in response.text


def test_stun_binding_returns_source_address(device_host):
    (address, port), local_port = stun.binding(device_host, 3478)
    assert port == local_port
    socket.inet_aton(address)


def test_backup(device):
    device.run_ssh("/var/www/redirect/current/bin/redirectdb backup redirect /tmp/redirect.sql")
    tables = device.run_ssh("grep -c 'INSERT INTO' /tmp/redirect.sql")
    assert int(tables) > 0, tables


def test_user_log(domain, artifact_dir):
    email = 'test_user_log@syncloud.test'
    password = 'pass123456'
    token = create_user(domain, email, password, artifact_dir)

    response = requests.post('https://api.{0}/user/log'.format(domain),
                             data={'token': token,
                                   'data': 'test_user_log',
                                   'include_support': False},
                             verify=False)
    assert response.status_code == 200, response.text

    email = smtp.wait_for_body('test_user_log')
    assert email is not None, 'Server should send email with log'
    smtp.clear()


def test_user_log_include_support(domain, artifact_dir):
    email = 'test_user_log_include_support@syncloud.test'
    password = 'pass123456'
    token = create_user(domain, email, password, artifact_dir)

    response = requests.post('https://api.{0}/user/log'.format(domain),
                             data={'token': token,
                                   'data': 'test_user_log_include_support',
                                   'include_support': True},
                             verify=False)
    assert response.status_code == 200, response.text

    email = smtp.wait_for_body('test_user_log_include_support')
    assert email is not None, 'Server should send email with log'
    smtp.clear()


def test_certbot_support(domain, artifact_dir):
    email = 'test_certbot_support@syncloud.test'
    password = 'pass123456'
    token = create_user(domain, email, password, artifact_dir)

    user_domain = 'test-certbot-support.{}'.format(domain)
    update_token = api.domain_acquire(domain, user_domain, email, password)

    response = requests.post('https://api.{0}/certbot/present'.format(domain),
                             json={
                                 'token': update_token,
                                 'fqdn': '_certbot.{}'.format(user_domain),
                                 'values': ['value1']
                             },
                             verify=False)
    assert response.status_code == 200, response.text

    response = requests.post('https://api.{0}/certbot/present'.format(domain),
                             json={
                                 'token': update_token,
                                 'fqdn': '_certbot.{}'.format(user_domain),
                                 'values': ['value1', 'value2']
                             },
                             verify=False)
    assert response.status_code == 200, response.text

    response = requests.post('https://api.{0}/certbot/cleanup'.format(domain),
                             json={
                                 'token': update_token,
                                 'fqdn': '_certbot.{}'.format(user_domain)
                             },
                             verify=False)
    assert response.status_code == 200, response.text

    response = requests.post('https://api.{0}/certbot/cleanup'.format(domain),
                             json={
                                 'token': update_token,
                                 'fqdn': '_certbot.{}'.format(user_domain)
                             },
                             verify=False)
    assert response.status_code == 200, response.text


RELAY_ADDRESS = '10.0.0.99'
FRP_VERSION = '0.70.0'
BACKEND_BODY = 'relay-backend-ok'
BACKEND_PORT = 18443
BIG_BODY = ('x' * 65536).encode()


@pytest.fixture(scope='function')
def mail_device(device_host):
    device = Device(device_host)
    device.reset()
    return device


@pytest.fixture(scope='session')
def frpc():
    url = 'https://github.com/fatedier/frp/releases/download/v{0}/frp_{0}_linux_amd64.tar.gz'.format(FRP_VERSION)
    work = tempfile.mkdtemp()
    tgz = join(work, 'frp.tgz')
    error = None
    for _ in range(5):
        try:
            urllib.request.urlretrieve(url, tgz)
            error = None
            break
        except Exception as e:
            error = e
            time.sleep(3)
    if error is not None:
        raise error
    with tarfile.open(tgz) as tar:
        tar.extractall(work)
    frpc_path = join(work, 'frp_{0}_linux_amd64'.format(FRP_VERSION), 'frpc')
    os.chmod(frpc_path, 0o755)
    return frpc_path


class RelayBackendHandler(BaseHTTPRequestHandler):
    def do_GET(self):
        body = BIG_BODY if self.path == '/big' else BACKEND_BODY.encode()
        self.send_response(200)
        self.send_header('Content-Type', 'text/plain')
        self.send_header('Content-Length', str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass


def relay_gen_cert(work_dir):
    cert = join(work_dir, 'backend.crt')
    key = join(work_dir, 'backend.key')
    subprocess.check_call([
        'openssl', 'req', '-x509', '-newkey', 'rsa:2048',
        '-keyout', key, '-out', cert, '-nodes', '-days', '1',
        '-subj', '/CN=relay-backend'])
    return cert, key


def relay_start_backend(work_dir):
    cert, key = relay_gen_cert(work_dir)
    httpd = HTTPServer(('127.0.0.1', BACKEND_PORT), RelayBackendHandler)
    context = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    context.load_cert_chain(cert, key)
    httpd.socket = context.wrap_socket(httpd.socket, server_side=True)
    threading.Thread(target=httpd.serve_forever, daemon=True).start()
    return httpd


def relay_write_frpc_config(path, server_addr, server_name, token, domain_name):
    config = (
        'serverAddr = "{addr}"\n'
        'serverPort = 443\n'
        'transport.tls.enable = true\n'
        'transport.tls.serverName = "{sni}"\n'
        'transport.tls.disableCustomTLSFirstByte = true\n'
        'metadatas.token = "{token}"\n'
        '\n'
        '[[proxies]]\n'
        'name = "{domain}"\n'
        'type = "https"\n'
        'customDomains = ["{domain}"]\n'
        'localIP = "127.0.0.1"\n'
        'localPort = {port}\n'
    ).format(addr=server_addr, sni=server_name, token=token, domain=domain_name, port=BACKEND_PORT)
    with open(path, 'w') as f:
        f.write(config)


def relay_start_frpc(frpc_path, work_dir, server_addr, server_name, token, domain_name, tag):
    config_path = join(work_dir, 'frpc-{0}.toml'.format(tag))
    log_path = join(work_dir, 'frpc-{0}.log'.format(tag))
    relay_write_frpc_config(config_path, server_addr, server_name, token, domain_name)
    log = open(log_path, 'w')
    process = subprocess.Popen([frpc_path, '-c', config_path], stdout=log, stderr=subprocess.STDOUT)
    return process, log_path


def relay_fetch(domain_name):
    return requests.get('https://{0}/'.format(domain_name), verify=False, timeout=5)


def test_relay_valid_token_tunnels_traffic(domain, device_host, artifact_dir, frpc):
    user_domain = 'relaye2e'
    domain_name = '{0}.{1}'.format(user_domain, domain)
    email = 'relay_e2e@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)
    token = api.domain_acquire(domain, domain_name, email, password)
    add_host_alias(user_domain, device_host, domain)

    work_dir = tempfile.mkdtemp()
    backend = relay_start_backend(work_dir)
    process, log_path = relay_start_frpc(frpc, work_dir, device_host, 'relay.{0}'.format(domain), token, domain_name, 'valid')
    try:
        body = None
        for _ in range(30):
            try:
                response = relay_fetch(domain_name)
                if response.status_code == 200:
                    body = response.text
                    break
            except Exception:
                pass
            time.sleep(2)
        assert body == BACKEND_BODY, open(log_path).read()
    finally:
        process.terminate()
        backend.shutdown()
        backend.server_close()


def test_relay_bad_token_rejected(domain, device_host, frpc):
    user_domain = 'relayneg'
    domain_name = '{0}.{1}'.format(user_domain, domain)
    add_host_alias(user_domain, device_host, domain)

    work_dir = tempfile.mkdtemp()
    bad_token = '00000000-0000-0000-0000-000000000000'
    process, log_path = relay_start_frpc(frpc, work_dir, device_host, 'relay.{0}'.format(domain), bad_token, domain_name, 'bad')
    try:
        time.sleep(10)
        got_backend = False
        try:
            got_backend = relay_fetch(domain_name).text == BACKEND_BODY
        except Exception:
            got_backend = False
        assert not got_backend, 'relay served traffic for a domain the token does not own'
    finally:
        process.terminate()


def test_relay_update_points_dns_at_relay(domain, artifact_dir):
    email = 'relay_dns@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)
    domain_name = 'relaydns.{0}'.format(domain)
    update_token = api.domain_acquire(domain, domain_name, email, password)

    response = requests.post('https://api.{0}/domain/update'.format(domain), json={
        'token': update_token,
        'ipv4_enabled': True,
        'relay': True,
        'web_protocol': 'https',
        'web_local_port': 443,
    }, verify=False)
    assert response.status_code == 200, response.text

    data = get_domain(update_token, domain)
    assert data['ip'] == RELAY_ADDRESS, data


def test_relay_monthly_limit_blocks_traffic(domain, device_host, artifact_dir, frpc):
    user_domain = 'relayquota'
    domain_name = '{0}.{1}'.format(user_domain, domain)
    email = 'relay_quota@syncloud.test'
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)
    token = api.domain_acquire(domain, domain_name, email, password)
    add_host_alias(user_domain, device_host, domain)

    work_dir = tempfile.mkdtemp()
    backend = relay_start_backend(work_dir)
    process, log_path = relay_start_frpc(frpc, work_dir, device_host, 'relay.{0}'.format(domain), token, domain_name, 'quota')
    try:
        up = False
        for _ in range(30):
            try:
                if relay_fetch(domain_name).status_code == 200:
                    up = True
                    break
            except Exception:
                pass
            time.sleep(2)
        assert up, open(log_path).read()

        time.sleep(4)

        for _ in range(5):
            try:
                requests.get('https://{0}/big'.format(domain_name), verify=False, timeout=5)
            except Exception:
                pass

        blocked = False
        for _ in range(20):
            try:
                if requests.get('https://{0}/big'.format(domain_name), verify=False, timeout=5).status_code != 200:
                    blocked = True
                    break
            except Exception:
                blocked = True
                break
            time.sleep(1)
        assert blocked, 'relay kept serving after exceeding the monthly limit\n' + open(log_path).read()
    finally:
        process.terminate()
        backend.shutdown()
        backend.server_close()


def test_relay_usage_persisted_and_served(domain, device_host, artifact_dir, frpc):
    user_domain = 'relayusage'
    domain_name = '{0}.{1}'.format(user_domain, domain)
    email = 'relay_usage@syncloud.test'
    password = 'pass123456'
    smtp.clear()
    create_user(domain, email, password, artifact_dir)
    token = api.domain_acquire(domain, domain_name, email, password)
    add_host_alias(user_domain, device_host, domain)

    work_dir = tempfile.mkdtemp()
    backend = relay_start_backend(work_dir)
    process, log_path = relay_start_frpc(frpc, work_dir, device_host, 'relay.{0}'.format(domain), token, domain_name, 'usage')
    try:
        up = False
        for _ in range(30):
            try:
                if relay_fetch(domain_name).status_code == 200:
                    up = True
                    break
            except Exception:
                pass
            time.sleep(2)
        assert up, open(log_path).read()

        session = requests.Session()
        login = session.post('https://www.{0}/api/user/login'.format(domain),
                             json={'email': email, 'password': password}, verify=False)
        assert login.status_code == 200, login.text

        used = 0
        for _ in range(20):
            try:
                requests.get('https://{0}/big'.format(domain_name), verify=False, timeout=5)
            except Exception:
                pass
            usage = session.get('https://www.{0}/api/relay/usage'.format(domain), verify=False)
            assert usage.status_code == 200, usage.text
            used = usage.json()['data']['used_bytes']
            if used > 0:
                break
            time.sleep(1)
        assert used > 0, 'relay usage was not persisted to and served from the db (used_bytes=0)\n' + open(log_path).read()
    finally:
        process.terminate()
        backend.shutdown()
        backend.server_close()


MAIL_INBOUND_PORT = 25


def mail_enable_relay(domain, update_token, relay=True):
    response = requests.post('https://api.{0}/domain/update'.format(domain), json={
        'token': update_token,
        'ipv4_enabled': True,
        'relay': relay,
        'web_protocol': 'https',
        'web_local_port': 443,
    }, verify=False)
    assert response.status_code == 200, response.text
    return get_domain(update_token, domain)


def mail_send(host, sender, recipient, subject, attempts=15):
    message = 'Subject: {0}\r\n\r\nhello\r\n'.format(subject)
    error = None
    for _ in range(attempts):
        try:
            server = smtplib.SMTP(host, MAIL_INBOUND_PORT, timeout=30)
            try:
                server.sendmail(sender, [recipient], message)
                return
            finally:
                server.quit()
        except Exception as e:
            error = e
            time.sleep(1)
    raise error


def mail_send_big(host, sender, recipient):
    server = smtplib.SMTP(host, MAIL_INBOUND_PORT, timeout=30)
    try:
        message = 'Subject: bulk\r\n\r\n{0}'.format(('x' * 900 + '\r\n') * 72)
        server.sendmail(sender, [recipient], message)
    finally:
        try:
            server.quit()
        except Exception:
            pass


def mail_send_starttls(host, sender, recipient, subject):
    server = smtplib.SMTP(host, MAIL_INBOUND_PORT, timeout=30)
    try:
        context = ssl.create_default_context()
        context.check_hostname = False
        context.verify_mode = ssl.CERT_NONE
        server.starttls(context=context)
        certificate = server.sock.getpeercert(binary_form=True)
        message = 'Subject: {0}\r\n\r\nhello\r\n'.format(subject)
        server.sendmail(sender, [recipient], message)
        return certificate
    finally:
        server.quit()


def certificate_text(der):
    path = join(tempfile.mkdtemp(), 'peer.der')
    with open(path, 'wb') as peer:
        peer.write(der)
    return subprocess.check_output(
        ['openssl', 'x509', '-inform', 'DER', '-in', path, '-noout', '-text']).decode()


def mail_domain(domain, device_host, artifact_dir, user_domain, email):
    domain_name = '{0}.{1}'.format(user_domain, domain)
    password = 'pass123456'
    create_user(domain, email, password, artifact_dir)
    update_token = api.domain_acquire(domain, domain_name, email, password)
    add_host_alias(user_domain, device_host, domain)
    mail_enable_relay(domain, update_token)
    return domain_name, update_token, password


def mail_tunnel(domain, device_host, artifact_dir, mail_device, user_domain, email):
    domain_name, update_token, password = mail_domain(
        domain, device_host, artifact_dir, user_domain, email)
    mail_device.tunnel(domain_name, update_token)
    return domain_name, password


def test_mail_inbound_delivers_through_the_tunnel(domain, device_host, artifact_dir, mail_device):
    domain_name, _ = mail_tunnel(domain, device_host, artifact_dir, mail_device,
                                 'mailin', 'mail_inbound@syncloud.test')

    mail_send(device_host, 'sender@example.com', 'user@{0}'.format(domain_name), 'inbound-e2e')

    delivered = mail_device.messages()
    assert delivered, 'the device never saw the message'
    assert 'inbound-e2e' in delivered[0]['body'], delivered
    assert domain_name in delivered[0]['recipients'][0], delivered


def test_mail_inbound_delivers_over_starttls(domain, device_host, artifact_dir, mail_device):
    domain_name, _ = mail_tunnel(domain, device_host, artifact_dir, mail_device,
                                 'mailtls', 'mail_inbound_tls@syncloud.test')
    add_host_alias('mailtls.mx', device_host, domain)
    mx_host = 'mailtls.mx.{0}'.format(domain)

    mail_send(device_host, 'sender@example.com', 'user@{0}'.format(domain_name), 'warmup')
    assert mail_device.messages(), 'inbound never worked before testing starttls'

    certificate = mail_send_starttls(mx_host, 'sender@example.com',
                                     'user@{0}'.format(domain_name), 'inbound-starttls')

    delivered = mail_device.messages(expected=2)
    assert len(delivered) == 2, delivered
    assert not delivered[0]['tls'], delivered
    assert 'inbound-starttls' in delivered[1]['body'], delivered
    assert delivered[1]['tls'], delivered
    names = certificate_text(certificate)
    assert '*.mx.{0}'.format(domain) in names, names


def test_mail_inbound_starttls_for_the_relay_host(domain, device_host, artifact_dir, mail_device):
    domain_name, _ = mail_tunnel(domain, device_host, artifact_dir, mail_device,
                                 'mailrelayhost', 'mail_relay_host@syncloud.test')
    add_host_alias('mx', device_host, domain)
    mx_host = 'mx.{0}'.format(domain)

    certificate = mail_send_starttls(mx_host, 'sender@example.com',
                                     'user@{0}'.format(domain_name), 'inbound-relay-host')

    delivered = mail_device.messages()
    assert 'inbound-relay-host' in delivered[-1]['body'], delivered
    assert delivered[-1]['tls'], delivered
    names = certificate_text(certificate)
    assert 'DNS:{0}'.format(mx_host) in names, names


def mail_starttls_without_sni(host):
    connection = socket.create_connection((host, MAIL_INBOUND_PORT), timeout=30)
    stream = connection.makefile('rwb')
    stream.readline()
    stream.write(b'EHLO verify.test\r\n')
    stream.flush()
    while True:
        line = stream.readline()
        if len(line) < 4 or line[3:4] != b'-':
            break
    stream.write(b'STARTTLS\r\n')
    stream.flush()
    ready = stream.readline()
    assert ready.startswith(b'220'), ready
    context = ssl.create_default_context()
    context.check_hostname = False
    context.verify_mode = ssl.CERT_NONE
    secure = context.wrap_socket(connection)
    certificate = secure.getpeercert(binary_form=True)
    secure.close()
    return certificate


def test_mail_inbound_starttls_without_sni(domain, device_host, artifact_dir, mail_device):
    domain_name, _ = mail_tunnel(domain, device_host, artifact_dir, mail_device,
                                 'mailnosni', 'mail_no_sni@syncloud.test')

    certificate = mail_starttls_without_sni(device_host)

    assert certificate, 'the server sent no certificate without sni'


def test_mail_inbound_device_rejects_recipient(domain, device_host, artifact_dir, mail_device):
    domain_name, _ = mail_tunnel(domain, device_host, artifact_dir, mail_device,
                                 'mailrcpt', 'mail_rcpt@syncloud.test')
    mail_send(device_host, 'sender@example.com', 'user@{0}'.format(domain_name), 'warmup')
    assert mail_device.messages(), 'inbound never worked before testing rejection'

    mail_device.behaviour(rcpt='reject')
    server = smtplib.SMTP(device_host, MAIL_INBOUND_PORT, timeout=30)
    try:
        server.ehlo()
        server.mail('sender@example.com')
        code, message = server.rcpt('user@{0}'.format(domain_name))
    finally:
        server.quit()

    assert code == 550, '{0} {1}'.format(code, message)
    assert len(mail_device.messages(expected=2, attempts=3)) == 1


def test_mail_inbound_device_rejects_message(domain, device_host, artifact_dir, mail_device):
    domain_name, _ = mail_tunnel(domain, device_host, artifact_dir, mail_device,
                                 'mailbody', 'mail_body@syncloud.test')
    mail_send(device_host, 'sender@example.com', 'user@{0}'.format(domain_name), 'warmup')
    assert mail_device.messages(), 'inbound never worked before testing rejection'

    mail_device.behaviour(data='reject')
    server = smtplib.SMTP(device_host, MAIL_INBOUND_PORT, timeout=30)
    try:
        server.ehlo()
        server.mail('sender@example.com')
        code, message = server.rcpt('user@{0}'.format(domain_name))
        assert code == 250, '{0} {1}'.format(code, message)
        data_code, data_message = server.data('Subject: refused\r\n\r\nbody\r\n')
    finally:
        server.quit()

    assert data_code == 554, '{0} {1}'.format(data_code, data_message)
    assert len(mail_device.messages(expected=2, attempts=3)) == 1


def test_mail_inbound_device_dropping_the_connection_defers(domain, device_host, artifact_dir, mail_device):
    domain_name, _ = mail_tunnel(domain, device_host, artifact_dir, mail_device,
                                 'maildrop', 'mail_drop@syncloud.test')
    mail_send(device_host, 'sender@example.com', 'user@{0}'.format(domain_name), 'warmup')
    assert mail_device.messages(), 'inbound never worked before testing the drop'

    mail_device.behaviour(data='drop')
    server = smtplib.SMTP(device_host, MAIL_INBOUND_PORT, timeout=30)
    try:
        server.ehlo()
        server.mail('sender@example.com')
        code, message = server.rcpt('user@{0}'.format(domain_name))
        assert code == 250, '{0} {1}'.format(code, message)
        data_code, data_message = server.data('Subject: dropped\r\n\r\nbody\r\n')
    finally:
        try:
            server.quit()
        except Exception:
            pass

    assert data_code == 451, '{0} {1}'.format(data_code, data_message)


def test_mail_inbound_second_domain_deferred(domain, device_host, artifact_dir, mail_device):
    first, _ = mail_tunnel(domain, device_host, artifact_dir, mail_device,
                           'mailone', 'mail_one@syncloud.test')
    second, _, _ = mail_domain(domain, device_host, artifact_dir,
                               'mailtwo', 'mail_two@syncloud.test')
    mail_send(device_host, 'sender@example.com', 'user@{0}'.format(first), 'warmup')
    assert mail_device.messages(), 'inbound never worked before testing two domains'

    server = smtplib.SMTP(device_host, MAIL_INBOUND_PORT, timeout=30)
    try:
        server.ehlo()
        server.mail('sender@example.com')
        first_code, first_message = server.rcpt('user@{0}'.format(first))
        second_code, second_message = server.rcpt('user@{0}'.format(second))
    finally:
        server.quit()

    assert first_code == 250, '{0} {1}'.format(first_code, first_message)
    assert second_code == 452, '{0} {1}'.format(second_code, second_message)


def test_mail_inbound_unknown_domain_rejected(domain, device_host):
    server = smtplib.SMTP(device_host, MAIL_INBOUND_PORT, timeout=30)
    try:
        server.ehlo()
        server.mail('sender@example.com')
        code, _ = server.rcpt('user@nosuchdevice.{0}'.format(domain))
        assert code == 550, code
    finally:
        server.quit()


def test_mail_inbound_usage_persisted_and_served(domain, device_host, artifact_dir, mail_device):
    email = 'mail_usage@syncloud.test'
    domain_name, password = mail_tunnel(domain, device_host, artifact_dir, mail_device,
                                        'mailusage', email)
    session = requests.Session()
    login = session.post('https://www.{0}/api/user/login'.format(domain),
                         json={'email': email, 'password': password}, verify=False)
    assert login.status_code == 200, login.text

    used = 0
    for _ in range(20):
        try:
            mail_send_big(device_host, 'sender@example.com', 'user@{0}'.format(domain_name))
        except Exception:
            pass
        usage = session.get('https://www.{0}/api/relay/usage'.format(domain), verify=False)
        assert usage.status_code == 200, usage.text
        used = usage.json()['data']['used_bytes']
        if used > 0:
            break
        time.sleep(1)
    assert used > 0, 'inbound mail bytes were not counted against relay usage'


def test_mail_inbound_monthly_limit_blocks_delivery(domain, device_host, artifact_dir, mail_device):
    domain_name, _ = mail_tunnel(domain, device_host, artifact_dir, mail_device,
                                 'mailquota', 'mail_quota@syncloud.test')
    mail_send(device_host, 'sender@example.com', 'user@{0}'.format(domain_name), 'quota-warmup')
    assert mail_device.messages(), 'inbound never worked before testing the limit'

    for _ in range(5):
        try:
            mail_send_big(device_host, 'sender@example.com', 'user@{0}'.format(domain_name))
        except Exception:
            pass

    blocked = False
    for _ in range(20):
        try:
            mail_send_big(device_host, 'sender@example.com', 'user@{0}'.format(domain_name))
        except Exception:
            blocked = True
            break
        time.sleep(1)
    assert blocked, 'inbound mail kept flowing after the monthly limit was exceeded'


def mx_records(device_host):
    response = requests.get('http://{0}:4566/faker/mx'.format(device_host), timeout=10)
    assert response.status_code == 200, response.text
    return response.json()


def txt_records(device_host):
    response = requests.get('http://{0}:4566/2013-04-01/hostedzone/faker/rrset'.format(device_host), timeout=10)
    assert response.status_code == 200, response.text
    records = {}
    for name, values in re.findall(r'<Name>([^<]*)</Name><Type>TXT</Type><TTL>\d+</TTL><ResourceRecords>(.*?)</ResourceRecords>',
                                   response.text):
        records[name] = [html.unescape(value) for value in re.findall(r'<Value>([^<]*)</Value>', values)]
    return records


def test_domain_update_publishes_dmarc(domain, device_host, artifact_dir):
    email = 'dmarc@syncloud.test'
    password = 'pass123456'
    domain_name = 'dmarc.{0}'.format(domain)
    create_user(domain, email, password, artifact_dir)
    update_token = api.domain_acquire(domain, domain_name, email, password)

    mail_enable_relay(domain, update_token, relay=False)

    records = txt_records(device_host)
    assert records.get('_dmarc.{0}.'.format(domain_name)) == ['"v=DMARC1; p=none"'], records


def test_mail_inbound_update_points_mx_at_the_relay(domain, device_host, artifact_dir):
    email = 'mail_mx@syncloud.test'
    password = 'pass123456'
    user_domain = 'mailmx'
    domain_name = '{0}.{1}'.format(user_domain, domain)
    create_user(domain, email, password, artifact_dir)
    update_token = api.domain_acquire(domain, domain_name, email, password)

    mail_enable_relay(domain, update_token, relay=False)
    before = mx_records(device_host).get('{0}.'.format(domain_name), [])
    assert before == ['1 {0}.'.format(domain_name)], before

    mail_enable_relay(domain, update_token, relay=True)

    after = mx_records(device_host).get('{0}.'.format(domain_name), [])
    assert after == ['1 {0}.mx.{1}.'.format(user_domain, domain)], after
