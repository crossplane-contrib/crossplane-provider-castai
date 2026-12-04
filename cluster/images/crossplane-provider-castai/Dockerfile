FROM alpine:3.25.0
RUN apk --no-cache upgrade && apk --no-cache add ca-certificates bash

ARG TARGETOS
ARG TARGETARCH
ARG CROSSPLANE_PROVIDER_VERSION

# The CAST AI Terraform provider is compiled into the provider binary and
# called in process. The image carries no Terraform CLI and no provider plugin.
ADD "bin/${TARGETOS}_${TARGETARCH}/provider" /usr/local/bin/provider
COPY licenses /usr/local/share/licenses

ENV USER_ID=65532
ENV CASTAI_ADDITIONAL_USER_AGENT crossplane-provider-castai/${CROSSPLANE_PROVIDER_VERSION}

USER ${USER_ID}
EXPOSE 8080

ENTRYPOINT ["provider"]
