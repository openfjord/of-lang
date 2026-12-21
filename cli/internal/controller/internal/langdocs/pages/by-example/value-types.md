---
title: Value types — The OpenFjord modeling language by example
---

# Value types

> Part of [the language by example](README.md).

A value type gives a name to a schema one time, so that many fields can use
the schema again.

<table>
<tr>
<td>

A value type is a statement with `is: ValueType`. Like a kind, it needs a
`definition`.

</td>
<td>

```yaml
# defs/types.of.yaml
Minutes:
  is: ValueType
  definition: A number of minutes.
```

</td>
</tr>
<tr>
<td>

The other keys are the schema: a type and the keywords that go with it. A
number of minutes is a whole number from 1 to 1440.

</td>
<td>

```yaml
  type: integer
  minimum: 1
  maximum: 1440
```

</td>
</tr>
<tr>
<td>

`examples` lists values that the value type allows, and `notExamples` values
that it does not. Both are optional. `check` tests each value against the
schema.

</td>
<td>

```yaml
  examples: [15, 1440]
  notExamples: [0, 1441]
```

</td>
</tr>
<tr>
<td>

A file imports each name that it uses but does not define. The file of the
job imports `Minutes`.

</td>
<td>

```yaml
# defs/job.of.yaml
import:
  - from: file:types.of.yaml
    use: [Minutes]
```

</td>
</tr>
<tr>
<td>

A field names the value type as its `type`. Two fields of the job use
`Minutes`: the time between two starts, and the longest time that one run
can take.

</td>
<td>

```yaml
Job:
  is: Kind
  definition: A program that runs on a schedule.
  fields:
    name:
      type: string
    everyMinutes:
      type: Minutes
    timeoutMinutes:
      type: Minutes
```

</td>
</tr>
<tr>
<td>

A link connects `Job` to the rest of the package: a job can wait for a
different job. A kind that nothing refers to is an error ([connected
definitions](../../language/reference/package.md#connected-definitions)).

</td>
<td>

```yaml
runsAfter:
  is: Link
  from: Job
  to: Job
  reads: "{from} runs after {to}"
  definition: The first job starts only when the second job has finished.
```

</td>
</tr>
<tr>
<td>

A test holds two jobs. Each value is a valid number of minutes, so the
facts are valid.

</td>
<td>

```yaml
# tests/matches/only-the-report-can-run-into-its-next-start.of.yaml
import:
  - from: file:../../defs/job.of.yaml
    use: [Job]

onlyTheReportCanRunIntoItsNextStart:
  is: Test
  says: Only the report job can run for longer than the time between two starts.
  facts:
    - name: job/backup
      kind: Job
      fields:
        name: backup
        everyMinutes: 1440
        timeoutMinutes: 120
    - name: job/report
      kind: Job
      fields:
        name: report
        everyMinutes: 15
        timeoutMinutes: 30
```

</td>
</tr>
<tr>
<td>

A value type is a type of its own. A comparison needs two values of the
same type, and the two fields both name `Minutes`. Thus, the pattern under
`matches` can compare them. `are` lists the rows that the pattern must
find: the report job only.

</td>
<td>

```yaml
  expect:
    matches:
      - match:
          - kind: { name: Job, as: $job }
        filter:
          - node: $job
            field: timeoutMinutes
            is above:
              same as:
                node: $job
                field: everyMinutes
        are:
          - $job: job/report
```

</td>
</tr>
</table>

`test` runs the test:

```console
$ of-lang test value-types
✓ onlyTheReportCanRunIntoItsNextStart   matched as expected
1 passed, 0 failed
```

More about this: [value types](../../language/reference/kind.md#value-types).
