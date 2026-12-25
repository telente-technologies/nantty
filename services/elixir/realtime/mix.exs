defmodule Realtime.MixProject do
  use Mix.Project

  def project do
    [
      app: :realtime,
      version: "0.1.0",
      elixir: "~> 1.20",
      elixirc_paths: ["lib"],
      start_permanent: Mix.env() == :prod,
      deps: deps(),
      listeners: [Phoenix.CodeReloader]
    ]
  end

  def application do
    [mod: {Realtime.Application, []}, extra_applications: [:logger, :runtime_tools, :inets, :ssl]]
  end

  defp deps do
    [
      {:phoenix, github: "phoenixframework/phoenix", tag: "v1.8.19", override: true},
      {:phoenix_pubsub, github: "phoenixframework/phoenix_pubsub", tag: "v2.4.1", override: true},
      {:telemetry_metrics, "~> 1.0"},
      {:telemetry_poller, "~> 1.0"},
      {:telemetry_metrics_prometheus_core, "~> 1.2"},
      {:jason, "~> 1.4"},
      {:jose, github: "potatosalad/erlang-jose", tag: "1.11.13"},
      {:dns_cluster, "~> 0.3.1"},
      {:bandit, github: "mtrudel/bandit", tag: "1.16.0", override: true},
      {:plug, github: "elixir-plug/plug", tag: "v1.21.0", override: true},
      {:plug_crypto, github: "elixir-plug/plug_crypto", tag: "v2.2.1", override: true},
      {:amqp, "~> 4.3"}
    ]
  end
end
