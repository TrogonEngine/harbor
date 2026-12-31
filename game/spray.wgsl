// A thin, aerated sheet. The edge fans out, breaks into filaments
// and loses density as it stretches. Particle coordinates move with
// the rising sheet, keeping the strands coherent as the water falls.
fn surface(p: Particle) -> Surface {
    let y = 0.5+0.5*p.uv.y;
    let edge = abs(p.uv.x);
    let s = p.seed*91.37;
    let slope = p.uv.x/(0.46+0.69*y);
    let curl = noise2(vec2<f32>(s+slope*3.4,3.7*y-2.1*p.age));
    let u = slope+0.15*(curl-0.5)+0.044*y*sin(7.0*s);
    let strands = fbm(vec2<f32>(u*10.5+s,2.8*y-1.6*p.age));
    let fragments = noise2(vec2<f32>(u*32.0+s,17.0*y-3.0*p.age));
    let fine = noise2(vec2<f32>(u*57.0+s,39.0*y-5.0*p.age));
    let spray = 0.43*strands+0.27*fragments+0.30*fine;
    let falloff = (1.0-smoothstep(0.64,1.0,edge))*(1.0-smoothstep(0.81,1.0,y))*smoothstep(0.0,0.17,y);
    let fan = (1.0-smoothstep(0.41,1.02,abs(u))) * (1.0-smoothstep(0.05,0.51,y-0.36*strands));
    let mist = max(0.0,1.0-dot(p.uv,p.uv));
    let foam = smoothstep(0.34,0.79,spray)*fan;
    let veil = smoothstep(0.44,0.79,spray+0.12*strands-0.11*y);
    let alpha = falloff*(0.51*foam+0.37*veil+0.105*mist*curl);
    return painted(vec4<f32>(p.color.rgb*(0.79+0.42*fine),p.color.a*alpha));
}
