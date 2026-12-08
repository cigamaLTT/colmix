#pragma once
#include <arpa/inet.h>
#include <openssl/pem.h>
#include <openssl/ssl.h>
#include <openssl/x509v3.h>

#include "WiFi.h"
// Cùng cách dùng với thư viện trên ESP32, phần mã hóa do OpenSSL làm. Kiểm tra chứng chỉ thật.
struct WiFiClientSecure : WiFiClient {
  SSL_CTX* ctx = nullptr;
  SSL* ssl = nullptr;

  void setHandshakeTimeout(int) {}
  void setCACert(const char* pem) {
    ctx = SSL_CTX_new(TLS_client_method());
    BIO* bio = BIO_new_mem_buf(pem, -1);
    if (X509* ca = PEM_read_bio_X509(bio, nullptr, nullptr, nullptr)) X509_STORE_add_cert(SSL_CTX_get_cert_store(ctx), ca);
    BIO_free(bio);
    SSL_CTX_set_verify(ctx, SSL_VERIFY_PEER, nullptr);
    SSL_CTX_set_max_proto_version(ctx, TLS1_2_VERSION);  // giống ESP32
    signal(SIGPIPE, SIG_IGN);
  }
  int connect(const char* h, uint16_t p) override {
    stop();
    if (!WiFiClient::connect(h, p)) return 0;
    ssl = SSL_new(ctx);
    in_addr ip;
    if (inet_pton(AF_INET, h, &ip) == 1) X509_VERIFY_PARAM_set1_ip_asc(SSL_get0_param(ssl), h);
    else SSL_set1_host(ssl, h);
    SSL_set_tlsext_host_name(ssl, h);
    SSL_set_fd(ssl, fd);
    if (SSL_connect(ssl) == 1) return 1;
    stop();
    return 0;
  }
  size_t write(uint8_t b) override { return write(&b, 1); }
  size_t write(const uint8_t* b, size_t n) override {
    while (wifiHang && memmem(b, n, "/log", 4)) delay(20);
    if (!ssl) return 0;
    int k = SSL_write(ssl, b, n);
    return k < 0 ? 0 : k;
  }
  int available() override {
    if (!ssl) return 0;
    if (SSL_pending(ssl)) return 1;
    pollfd p{fd, POLLIN, 0};
    if (poll(&p, 1, 0) < 1) return 0;
    char c;
    if (SSL_peek(ssl, &c, 1) == 1) return 1;
    stop();
    return 0;
  }
  int read() override {
    uint8_t b;
    return ssl && SSL_read(ssl, &b, 1) == 1 ? b : -1;
  }
  int read(uint8_t* b, size_t n) override { return ssl ? SSL_read(ssl, b, n) : -1; }
  void stop() override {
    if (ssl) SSL_free(ssl);
    ssl = nullptr;
    WiFiClient::stop();
  }
  uint8_t connected() override {
    if (!wifiUp) stop();
    available();
    return ssl != nullptr;
  }
  operator bool() override { return ssl != nullptr; }
};
