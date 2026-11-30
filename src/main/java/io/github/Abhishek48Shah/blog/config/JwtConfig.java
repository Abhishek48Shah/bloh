package io.github.Abhishek48Shah.blog.config;

import org.springframework.security.converter.RsaKeyConverters;
import org.springframework.security.oauth2.jwt.JwtDecoder;
import org.springframework.security.oauth2.jwt.JwtEncoder;
import org.springframework.security.oauth2.jwt.NimbusJwtDecoder;
import org.springframework.security.oauth2.jwt.NimbusJwtEncoder;
import org.springframework.boot.context.properties.ConfigurationProperties;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.core.io.Resource;
import java.security.interfaces.RSAPrivateKey;
import java.security.interfaces.RSAPublicKey;
import java.io.IOException;
import java.io.InputStream;

/**
 * JwtConfig
 */
@Configuration
@ConfigurationProperties(prefix = "jwt")
public class JwtConfig {
    private Resource jwtPublicKey;
    private Resource jwtPrivateKey;

    public record JwtProperties(String expiration, String issure, String algorithm) {
    }

    @Bean
    public RSAPublicKey rsaPublicKey() throws IOException {
        try (InputStream key = jwtPublicKey.getInputStream()) {
            return RsaKeyConverters.x509().convert(key);
        }
    }

    @Bean
    public RSAPrivateKey rsaPrivateKey() throws IOException {
        try (InputStream key = jwtPrivateKey.getInputStream()) {
            return RsaKeyConverters.pkcs8().convert(key);
        }
    }

    @Bean
    public JwtDecoder decoder(RSAPublicKey publicKey) {
        return NimbusJwtDecoder.withPublicKey(publicKey).build();
    }

    @Bean
    public JwtEncoder encoder(RSAPrivateKey privateKey, RSAPublicKey publicKey) {
        return NimbusJwtEncoder.withKeyPair(publicKey, privateKey).build();
    }
}
