import SignIn from "./sign-in";

export default function Home() {
  return (
    <main><title>IIITGSolve</title>
      <div className="home-intro"><span className="home-kicker">IIIT GUWAHATI / PROGRAMMING</span><h1>Think clearly. Solve daily.</h1>
      <p>Daily challenges, Sunday contests and division standings for IIIT Guwahati students.</p></div>
      <SignIn />
    </main>
  );
}
