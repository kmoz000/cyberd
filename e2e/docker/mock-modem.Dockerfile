# Mock Modem Server for testing
FROM python:3.9-slim

WORKDIR /app

COPY fixtures/mock_modem.py /app/

RUN chmod +x /app/mock_modem.py

EXPOSE 12345 12346

CMD ["python3", "/app/mock_modem.py"]
