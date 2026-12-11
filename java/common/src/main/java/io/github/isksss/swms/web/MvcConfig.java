package io.github.isksss.swms.web;

import java.util.Set;

import org.springframework.boot.webmvc.autoconfigure.WebMvcRegistrations;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.web.method.HandlerMethod;
import org.springframework.web.servlet.mvc.method.RequestMappingInfo;
import org.springframework.web.servlet.mvc.method.annotation.RequestMappingHandlerMapping;

import jakarta.servlet.ServletException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletRequestWrapper;

/**
 * Spring MVC の設定。OPTIONS も他の未定義メソッドと同じく 405（未定義のパスなら 404）にする
 * （Spring MVC は既定で OPTIONS に 200 と Allow ヘッダーを返すが、Go の実装は 405 を返す）。
 */
@Configuration(proxyBeanMethods = false)
public class MvcConfig {

    @Bean
    WebMvcRegistrations swmsWebMvcRegistrations() {
        return new WebMvcRegistrations() {
            @Override
            public RequestMappingHandlerMapping getRequestMappingHandlerMapping() {
                return new NoOptionsHandlerMapping();
            }
        };
    }

    static final class NoOptionsHandlerMapping extends RequestMappingHandlerMapping {
        @Override
        protected HandlerMethod handleNoMatch(Set<RequestMappingInfo> infos, String lookupPath,
                HttpServletRequest request) throws ServletException {
            if ("OPTIONS".equals(request.getMethod())) {
                // OPTIONS を特別扱いさせないため、どの API にも無いメソッドとして照合する
                request = new HttpServletRequestWrapper(request) {
                    @Override
                    public String getMethod() {
                        return "UNDEFINED";
                    }
                };
            }
            return super.handleNoMatch(infos, lookupPath, request);
        }
    }
}
