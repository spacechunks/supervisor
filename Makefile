MC_VERSION  ?= 1.21.4
PAPER_BUILD ?= latest
PAPER_API := https://fill.papermc.io/v3/projects/paper/versions/$(MC_VERSION)/builds/$(PAPER_BUILD)
WORK := ./work
PAPER_JAR := $(WORK)/paper-$(MC_VERSION)-$(PAPER_BUILD).jar

.PHONY: mocks
mocks:
	go tool mockery

.PHONY: dev
dev-java-25: $(PAPER_JAR)
	@docker build -f ./build/java25.dockerfile -t supervisor:test . && \
	 docker run --rm -it --name supervisor-dev \
	 -p 25565:25565 \
	 -v "./work/paper-$(MC_VERSION)-$(PAPER_BUILD).jar:/opt/mc/server.jar" \
	 -v "./dev/image-config.json:/opt/mc/image-config.json" supervisor:test

$(PAPER_JAR):
	@mkdir -p work/
	@set -eo pipefail; \
     url=$$(curl -fsSL "$(PAPER_API)" | jq -er '.downloads."server:default".url'); \
     echo "Downloading $$url"; \
     curl -fsSL -o $(WORK)/paper-$(MC_VERSION)-$(PAPER_BUILD).jar "$$url"