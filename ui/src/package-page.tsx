import { api } from "./api/client";

// The package of the folder where `of-lang ui` runs: the first thing the app
// reads. The map takes its place once the map's endpoint is served.
export function PackagePage() {
  const { data, error, isPending } = api.useQuery("get", "/package");

  if (isPending) {
    return <main className="page">Reading the package…</main>;
  }
  if (error !== null) {
    return <main className="page">The package could not be read.</main>;
  }
  return (
    <main className="page">
      <header>
        <h1>{data.name}</h1>
        <p className="muted">version {data.packageVersion}</p>
      </header>
      <section>
        <h2>Files of defs/</h2>
        <ul className="mono">
          {data.files.map((file) => (
            <li key={file}>{file}</li>
          ))}
        </ul>
      </section>
      <section>
        <h2>Tags</h2>
        {data.tags.length === 0 ? (
          <p className="muted">The package has no tags.</p>
        ) : (
          <dl>
            {data.tags.map((tag) => (
              <div key={tag.name}>
                <dt>{tag.name}</dt>
                <dd>{tag.description}</dd>
              </div>
            ))}
          </dl>
        )}
      </section>
      <section>
        <h2>Dependencies</h2>
        {data.dependencies.length === 0 ? (
          <p className="muted">The package has no dependencies.</p>
        ) : (
          <ul className="mono">
            {data.dependencies.map((dep) => (
              <li key={dep.name}>
                {dep.name} {dep.version}
              </li>
            ))}
          </ul>
        )}
      </section>
    </main>
  );
}
