import ProblemPage from "../../../daily/[id]/workspace";

export default function ContestProblem({params}:{params:Promise<{id:string}>}) {
  return <ProblemPage params={params} contest/>;
}
