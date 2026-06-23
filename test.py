import json

import requests

baseURL = "http://localhost:8080/"


def test_api():
    """Testing for the api response"""
    response = requests.get(baseURL)

    assert response.status_code == 200

    assert response.text == "Hello World!!"


def test_upload_data():
    json_string = '{"name": "Subham", "age": 24}'
    response = requests.post(f"{baseURL}/uploadUser", json_string)
    assert response.status_code == 201


def test_upload_get():
    json_string = '{"name": "Subham", "age": 24}'
    response = requests.get(f"{baseURL}/uploadUser", json_string)
    assert response.status_code == 405
