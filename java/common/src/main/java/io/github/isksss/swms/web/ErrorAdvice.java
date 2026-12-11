package io.github.isksss.swms.web;

import java.io.IOException;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.web.HttpRequestMethodNotSupportedException;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;
import org.springframework.web.servlet.NoHandlerFoundException;
import org.springframework.web.servlet.resource.NoResourceFoundException;

import io.github.isksss.swms.error.AppException;
import io.github.isksss.swms.error.ErrorBody;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import tools.jackson.databind.json.JsonMapper;

/** 例外をエラーレスポンスにする（docs/03_API共通仕様.md のエラーレスポンス）。5xx はスタックトレース付きで ERROR ログに出す。 */
@RestControllerAdvice
public class ErrorAdvice {

    private static final Logger log = LoggerFactory.getLogger(ErrorAdvice.class);

    @ExceptionHandler(AppException.class)
    ResponseEntity<ErrorBody> app(AppException e, HttpServletRequest req) {
        if (e.status() >= 500) {
            log.error("{} requestId={}", e.code(), req.getAttribute(RequestAttrs.REQUEST_ID),
                    e.getCause() != null ? e.getCause() : new Exception(e.code()));
        }
        return response(e);
    }

    /** 未定義のパス。 */
    @ExceptionHandler({NoHandlerFoundException.class, NoResourceFoundException.class})
    ResponseEntity<ErrorBody> notFound() {
        return response(AppException.notFound());
    }

    /** 定義済みパスへの未定義メソッド。 */
    @ExceptionHandler(HttpRequestMethodNotSupportedException.class)
    ResponseEntity<ErrorBody> methodNotAllowed() {
        return response(AppException.methodNotAllowed());
    }

    /** 想定外のエラー。 */
    @ExceptionHandler(Exception.class)
    ResponseEntity<ErrorBody> unexpected(Exception e, HttpServletRequest req) {
        log.error("{} requestId={}", e, req.getAttribute(RequestAttrs.REQUEST_ID), e);
        return response(AppException.internal());
    }

    static ResponseEntity<ErrorBody> response(AppException e) {
        return ResponseEntity.status(e.status()).contentType(MediaType.APPLICATION_JSON).body(e.body());
    }

    /** MVC の外（Spring Security のフィルター）でエラーレスポンスを書く。 */
    static void write(HttpServletResponse res, JsonMapper mapper, AppException e) throws IOException {
        res.setStatus(e.status());
        res.setContentType(MediaType.APPLICATION_JSON_VALUE);
        res.getOutputStream().write(mapper.writeValueAsBytes(e.body()));
    }
}
