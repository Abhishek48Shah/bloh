package io.github.Abhishek48Shah.blog.auth;

import java.util.Optional;

import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.security.oauth2.jwt.JwtDecoder;
import org.springframework.security.oauth2.jwt.JwtEncoder;
import org.springframework.stereotype.Service;

import io.github.Abhishek48Shah.blog.config.JwtConfig.JwtProperties;
import io.github.Abhishek48Shah.blog.exception.BadRequestException;

@Service
public class AuthService {
    private final UserRepository userRepository;
    private final PasswordEncoder passwordEncoder;
    private final JwtEncoder encoder;
    private JwtProperties jwtProperties;

    public AuthService(UserRepository userRepository, PasswordEncoder passwordEncoder, JwtEncoder encoder,
            JwtProperties jwtProperties) {
        this.userRepository = userRepository;
        this.passwordEncoder = passwordEncoder;
        this.encoder = encoder;
        this.jwtProperties = jwtProperties;
    }

    public void register(RegisterRequest request) {
        Optional<User> result = userRepository.findByEmail(request.email());
        if (!result.isPresent()) {
            throw new BadRequestException("The request could not processed deu to invalid input");
        }
        String hashedPassword = passwordEncoder.encode(request.password());
        RegisterRequest data = request.withHashedPassword(request, hashedPassword);
        User user = userRepository.save(request);

    }

}
